const API = '';
let allLinks = [];

function switchTab(name, btn) {
    document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
    btn.classList.add('active');
    document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
    document.getElementById('tab-' + name).classList.add('active');
    if (name === 'links') renderLinks();
}

async function createLink() {
    const url = document.getElementById('original-url').value.trim();
    const msg = document.getElementById('create-msg');
    if (!url) { showMsg(msg, 'Введите URL', 'err'); return; }

    const body = { original_url: url };
    const code = document.getElementById('custom-code').value.trim();
    const exp  = document.getElementById('expires-at').value;
    if (code) body.custom_code = code;
    if (exp)  body.expires_at  = new Date(exp).toISOString();

    try {
        const res  = await fetch(API + '/shorten', {
            method:  'POST',
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify(body),
        });
        const data = await res.json();
        if (!res.ok) { showMsg(msg, data.error || 'Ошибка', 'err'); return; }

        allLinks.unshift(data);
        const shortURL = `${location.origin}/s/${data.short_code}`;
        const el = document.getElementById('create-result');
        document.getElementById('result-url').textContent = shortURL;
        document.getElementById('result-url').href = shortURL;
        el.style.display = 'flex';
        showMsg(msg, 'Создано!', 'ok');

        document.getElementById('original-url').value = '';
        document.getElementById('custom-code').value  = '';
        document.getElementById('expires-at').value   = '';
    } catch (e) {
        showMsg(msg, 'Сетевая ошибка', 'err');
    }
}

function copyResult() {
    const url = document.getElementById('result-url').textContent;
    navigator.clipboard.writeText(url).then(() => {
        showMsg(document.getElementById('create-msg'), 'Скопировано!', 'ok');
    });
}

function renderLinks(filter = '') {
    const list = document.getElementById('links-list');
    const filtered = allLinks.filter(l =>
        l.short_code.includes(filter) || l.original_url.includes(filter)
    );
    if (!filtered.length) {
        list.innerHTML = `<div class="empty">${filter ? 'Ничего не найдено' : 'Нет созданных ссылок'}</div>`;
        return;
    }
    list.innerHTML = filtered.map(l => `
    <div class="link-row" id="lr-${l.short_code}">
      <div class="link-code">${l.short_code}</div>
      <div class="link-url" title="${esc(l.original_url)}">${esc(l.original_url)}</div>
      <div class="link-actions">
        <button class="btn btn-sm" onclick="copyCode('${location.origin}/s/${l.short_code}')">copy</button>
        <button class="btn btn-sm" onclick="goAnalytics('${l.short_code}')">stat</button>
        <button class="btn btn-danger" onclick="deleteLink('${l.short_code}')">del</button>
      </div>
    </div>
  `).join('');
}

function filterLinks() {
    renderLinks(document.getElementById('search').value.trim());
}

async function deleteLink(code) {
    if (!confirm(`Удалить /${code}?`)) return;
    try {
        const res = await fetch(API + '/links/' + code, { method: 'DELETE' });
        if (res.ok || res.status === 204) {
            allLinks = allLinks.filter(l => l.short_code !== code);
            renderLinks(document.getElementById('search').value.trim());
        } else {
            const d = await res.json();
            alert(d.error || 'Ошибка');
        }
    } catch (e) { alert('Сетевая ошибка'); }
}

function goAnalytics(code) {
    const btns = document.querySelectorAll('.nav-btn');
    switchTab('analytics', btns[2]);
    document.getElementById('analytics-code').value = code;
    loadAnalytics();
}

async function loadAnalytics() {
    const code = document.getElementById('analytics-code').value.trim();
    if (!code) return;

    try {
        const res  = await fetch(API + '/analytics/' + code);
        const data = await res.json();
        if (!res.ok) { alert(data.error || 'Не найдено'); return; }

        document.getElementById('stat-total').textContent = data.total_clicks;
        document.getElementById('stat-days').textContent  = data.by_day.length;
        document.getElementById('stat-ua').textContent    = data.by_user_agent.length;

        renderChart('chart-days', data.by_day, d => ({
            label: new Date(d.date).toLocaleDateString('ru', { day: '2-digit', month: '2-digit' }),
            value: d.clicks,
        }));

        renderChart('chart-ua', data.by_user_agent, d => ({
            label: parseUA(d.user_agent),
            value: d.clicks,
        }));

        const tbody = document.getElementById('clicks-body');
        tbody.innerHTML = data.recent_clicks.length
            ? data.recent_clicks.map(c => `
          <tr>
            <td>${new Date(c.clicked_at).toLocaleString('ru')}</td>
            <td>${c.ip_address || '—'}</td>
            <td>${parseUA(c.user_agent)}</td>
            <td>${c.source || '—'}</td>
          </tr>`).join('')
            : '<tr><td colspan="4" class="empty">Нет данных</td></tr>';

        document.getElementById('analytics-data').style.display = '';
    } catch (e) { alert('Сетевая ошибка'); }
}

function renderChart(id, items, mapper) {
    const el  = document.getElementById(id);
    if (!items.length) { el.innerHTML = '<div class="empty" style="padding:1rem">Нет данных</div>'; return; }
    const mapped = items.map(mapper);
    const max    = Math.max(...mapped.map(i => i.value), 1);
    el.innerHTML = mapped.map(i => `
    <div class="bar-row">
      <div class="bar-label">${i.label}</div>
      <div class="bar-track"><div class="bar-fill" style="width:${(i.value/max*100).toFixed(1)}%"></div></div>
      <div class="bar-count">${i.value}</div>
    </div>`).join('');
}

function parseUA(ua) {
    if (!ua) return '—';
    if (ua.includes('Chrome'))         return 'Chrome';
    if (ua.includes('Firefox'))        return 'Firefox';
    if (ua.includes('Safari'))         return 'Safari';
    if (ua.includes('curl'))           return 'curl';
    if (ua.includes('Go-httphandler-client')) return 'Go HTTP';
    return ua.slice(0, 28) + (ua.length > 28 ? '…' : '');
}

function copyCode(text) {
    navigator.clipboard.writeText(text);
}

function showMsg(el, text, type) {
    el.textContent  = text;
    el.className    = 'msg ' + type;
    setTimeout(() => { el.textContent = ''; el.className = 'msg'; }, 3000);
}

function esc(s) {
    return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}
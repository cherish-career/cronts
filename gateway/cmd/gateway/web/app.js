'use strict';

const $ = selector => document.querySelector(selector);
const $$ = selector => document.querySelectorAll(selector);
const icons = {
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21v-1a6 6 0 0 1 6-6h4a6 6 0 0 1 6 6v1"/>',
  lock: '<rect x="5" y="10" width="14" height="11" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3m-4 5v2"/>',
  eye: '<path d="M2 12Q12-4 22 12 12 28 2 12Z"/><circle cx="12" cy="12" r="3"/>',
  hide: '<path d="m3 3 18 18M9 5q7-2 13 7l-3 4M6 6l-4 6q6 9 14 6"/>',
  arrow: '<path d="M4 12h16m-7-7 7 7-7 7"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  history: '<path d="M3 10a9 9 0 1 1 2 8M3 5v5h5m4-3v5l3 2"/>',
  logout: '<path d="M11 4H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h6m-1-8h11m-5-5 5 5-5 5"/>',
  refresh: '<path d="M20 5v5h-5M4 19v-5h5M4 9a8.5 8.5 0 0 1 16 1M4 14a8.5 8.5 0 0 0 16 1"/>',
  plus: '<path d="M5 12h14M12 5v14"/>',
  layers: '<path d="m12 3 10 5-10 5L2 8Zm-10 9 10 5 10-5M2 16l10 5 10-5"/>',
  activity: '<path d="M2 12h5l3-9 4 18 3-9h5"/>',
  check: '<circle cx="12" cy="12" r="9"/><path d="m8 12 3 3 5-6"/>',
  alert: '<circle cx="12" cy="12" r="9"/><path d="M12 8v5m0 3v.2"/>',
  search: '<circle cx="10.5" cy="10.5" r="7"/><path d="m16 16 5 5"/>',
  left: '<path d="m15 6-6 6 6 6"/>',
  right: '<path d="m9 6 6 6-6 6"/>',
  x: '<path d="m6 6 12 12M6 18 18 6"/>'
};
function icon(name) {
  return `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.85"
    stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${icons[name]}</svg>`;
}
$$('[data-icon]').forEach(el => el.innerHTML = icon(el.dataset.icon));
$('.waves').innerHTML = Array.from({length: 24}, (_, i) =>
  `<path d="M0 ${190+i*3} C300 ${-60+i*9},350 ${330-i*8},670 ${4*i-50}"/>`).join('');

const views = {
  timers: {
    title:'定时任务', headers:['任务名称','所属应用','Cron 表达式','状态','下次执行时间','操作'],
    labels:['全部','已暂停','已启用'], styles:['','paused','active'], order:[0,2,1]
  },
  runs: {
    title:'执行记录', headers:['任务名称','所属应用','计划执行时间','执行状态','调度延迟','操作'],
    labels:['全部','执行中','成功','失败'], styles:['','running','active','failed'], order:[0,1,2,3]
  }
};
const callback = 'http://127.0.0.1:9001/cronts/callback';
const sessionKey = 'cronts-token';
const fmt = new Intl.DateTimeFormat('sv-SE', {timeZone:'Asia/Shanghai', dateStyle:'short', timeStyle:'medium'});
const formatTime = value => fmt.format(new Date(value));
const escapeHTML = value => String(value).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;');
let token = sessionStorage.getItem(sessionKey);
let view = 'timers', page = 1, statusFilter = 0, scope = null, rows = [];
let requestID = 0, busy = false, searchTimer, toastTimer;

function toast(message) {
  clearTimeout(toastTimer);
  $('#toast').textContent = message;
  $('#toast').hidden = false;
  toastTimer = setTimeout(() => $('#toast').hidden = true, 3800);
}

async function api(path, body) {
  const headers = {};
  if (token) headers.Authorization = 'Bearer ' + token;
  if (body) headers['Content-Type'] = 'application/json';
  const res = await fetch(path, {
    method:body ? 'POST' : 'GET', headers, body:JSON.stringify(body), cache:'no-store',
    signal:AbortSignal.timeout(10000)
  });
  if (res.status === 401) {
    if (path !== '/login') signOut('登录已过期，请重新登录');
    throw new Error('用户名或密码错误');
  }
  if (res.status >= 500) throw new Error('服务暂时不可用，请稍后重试');
  const result = await res.json();
  if (!res.ok) {
    const messages = {
      9021:'请检查任务名称、应用、Cron 表达式和回调地址',
      9024:'启用失败，请刷新后重试', 9025:'暂停失败，请刷新后重试'
    };
    throw new Error(messages[result.code] || '请求失败，请刷新后重试');
  }
  return result;
}

function signOut(message = '') {
  token = null;
  sessionStorage.removeItem(sessionKey);
  requestID++;
  clearTimeout(searchTimer);
  $$('dialog[open]').forEach(d => d.close());
  $('#new-task').reset();
  $('#details pre').textContent = '';
  $('#details dl').replaceChildren();
  $('tbody').replaceChildren();
  rows = [];
  $$('.stats strong').forEach(field => field.textContent = '–');
  $('#password').value = '';
  if ($('#password').type === 'text') $('#reveal').click();
  $('#login-error').textContent = message;
  $('#console').hidden = true;
  $('#signin').hidden = false;
  $('#toast').hidden = true;
  $('#password').focus();
}
async function start() {
  const profile = await api('/get_user_info');
  $('#account-name').textContent = profile.welcome;
  $('#avatar').textContent = profile.welcome.slice(0,1).toUpperCase();
  $('#signin').hidden = true;
  $('#console').hidden = false;
  switchView('timers');
}

$('#login').onsubmit = async event => {
  event.preventDefault();
  const submit = $('#login .primary');
  submit.disabled = true;
  $('#login-error').textContent = '';
  try {
    const result = await api('/login', { username:$('#username').value.trim(), password:$('#password').value });
    token = result.token;
    sessionStorage.setItem(sessionKey, token);
    $('#password').value = '';
    await start();
  } catch (err) {
    if (!$('#login-error').textContent) signOut(err.message);
  } finally {
    submit.disabled = false;
  }
};
$('#reveal').onclick = () => {
  const shown = $('#password').type === 'password';
  $('#password').type = shown ? 'text' : 'password';
  $('#reveal').setAttribute('aria-label', shown ? '隐藏密码' : '显示密码');
  $('#reveal').innerHTML = icon(shown ? 'hide' : 'eye');
};
$('#logout').onclick = () => signOut();

function switchView(next, timer = null) {
  view = next;
  scope = timer;
  clearTimeout(searchTimer);
  $('#search').value = '';
  $('#page-title').textContent = views[view].title;
  document.title = views[view].title + ' · cronts';
  $$('nav button').forEach(b => {
    if (b.dataset.view === view) b.setAttribute('aria-current', 'page');
    else b.removeAttribute('aria-current');
  });
  $('#scope').hidden = !scope;
  $('#scope').textContent = scope ? `${scope.name} · #${scope.id}　×` : '';
  $('thead').innerHTML = '<tr>' + views[view].headers.map(h => `<th>${h}</th>`).join('') + '</tr>';
  $('#statuses').innerHTML = views[view].order.map(n =>
    `<button data-status="${n}">${views[view].labels[n]}</button>`).join('');
  setStatus(0);
}
function setStatus(value) {
  statusFilter = value;
  $$('#statuses button').forEach(b => b.setAttribute('aria-pressed', Number(b.dataset.status) === value));
  load(1);
}

function badge(status) {
  return `<span class="badge ${views[view].styles[status]}">${views[view].labels[status]}</span>`;
}
function renderRow(row, index) {
  const timer = view === 'timers';
  const id = timer ? row.id : row.timerId;
  const name = `${escapeHTML(row.name)}<small>ID ${id}</small>`;
  let cells;
  if (timer) {
    const on = row.status === 2;
    cells = [name, escapeHTML(row.app), `<span class="mono">${escapeHTML(row.cron)}</span>`, badge(row.status),
      row.next ? formatTime(row.next) : on ? '无后续计划' : '—',
      `<button class="link" data-action="runs">执行记录</button><button class="link ${on?'pause':''}" data-action="toggle">${on?'暂停':'启用'}</button>`];
  } else {
    cells = [name, escapeHTML(row.app), formatTime(row.runTimer), badge(row.status),
      row.status === 1 ? '—' : row.costTime + ' ms',
      '<button class="link" data-action="detail">查看详情</button>'];
  }
  return `<tr data-index="${index}">` + cells.map((c,i) =>
    `<td data-label="${views[view].headers[i]}">${c}</td>`).join('') + '</tr>';
}

function emptyState() {
  const filtered = statusFilter || $('#search').value.trim();
  const timer = view === 'timers';
  $('#empty h2').textContent = filtered ? '没有匹配的结果' : timer ? '还没有定时任务' : '暂无执行记录';
  $('#empty p').textContent = filtered ? '试试其他关键词或任务状态。' : timer ?
    '新建任务并启用后，就能在这里查看下次执行时间。' : '任务开始执行后，结果会显示在这里。';
  const action = $('#empty-action');
  action.textContent = filtered ? '清除筛选' : timer ? '用示例创建任务' : '查看定时任务';
  action.onclick = () => {
    if (filtered) { $('#search').value = ''; setStatus(0); }
    else if (timer) openEditor(true);
    else switchView('timers');
  };
}

async function load(target = page, quiet = false) {
  if (!token) return;
  const id = ++requestID;
  const params = new URLSearchParams({view, page:target, status:statusFilter, search:$('#search').value.trim()});
  if (scope) params.set('timerId', scope.id);
  if (!quiet) {
    $('#refresh').disabled = true;
    $('tbody').replaceChildren();
    $('#empty').hidden = true;
    $('footer').hidden = true;
  }
  try {
    const {data} = await api('/api/cronts/dashboard?' + params);
    if (id !== requestID) return;
    const pages = Math.max(1, Math.ceil(data.count / data.pageSize));
    if (target > pages) return load(pages);
    page = target;
    const changed = !quiet || JSON.stringify(rows) !== JSON.stringify(data[view]);
    rows = data[view];
    for (const [key, value] of Object.entries(data.stats)) $('#' + key).textContent = value.toLocaleString();
    if (changed) $('tbody').innerHTML = rows.map(renderRow).join('');
    $('#empty').hidden = rows.length !== 0;
    if (!rows.length) emptyState();
    $('#count').textContent = `共 ${data.count} 条${view === 'timers' ? '任务' : '记录'}`;
    $('#pages').textContent = page + ' / ' + pages;
    $('#prev').disabled = page === 1;
    $('#next').disabled = page >= pages;
    $('footer').hidden = false;
    $('#fetch-error').hidden = true;
    $('#updated').textContent = formatTime(Date.now()).slice(-8) + ' 更新';
  } catch (err) {
    if (id !== requestID) return;
    $('#fetch-error').hidden = false;
    $('#fetch-error').textContent = '数据同步失败，请点击刷新重试。';
  } finally {
    if (id === requestID) $('#refresh').disabled = false;
  }
}
$$('nav button').forEach(b => b.onclick = () => switchView(b.dataset.view));
$('#statuses').onclick = e => { if (e.target.dataset.status) setStatus(Number(e.target.dataset.status)); };
$('#scope').onclick = () => switchView('runs');
$('#refresh').onclick = () => load();
$('#prev').onclick = () => load(page - 1);
$('#next').onclick = () => load(page + 1);
$('#search').oninput = () => {
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => load(1), 300);
};
setInterval(() => {
  if (token && !document.hidden && !$('#console').hidden && !busy && !$('#refresh').disabled && !$('dialog[open]')) load(page, true);
}, 15000);

function details(row) {
  const fields = [
    ['任务名称',escapeHTML(row.name)], ['所属应用',escapeHTML(row.app)],
    ['执行编号','#' + row.taskId], ['执行状态',badge(row.status)],
    ['计划时间',formatTime(row.runTimer)], ['调度延迟',row.status === 1 ? '—' : row.costTime + ' ms']
  ];
  $('#details dl').innerHTML = fields.map(([key,value]) => `<dt>${key}</dt><dd>${value}</dd>`).join('');
  let result = row.output || (row.status === 1 ? '等待回调返回' : '无返回内容');
  try { result = JSON.stringify(JSON.parse(result), null, 2); } catch { /* Plain text response. */ }
  $('#details pre').textContent = result;
  $('#details').showModal();
}

function enable(app, timerId) {
  return api('/api/cronts/enableTimer?' + new URLSearchParams({app, timerId}));
}
$('tbody').onclick = async e => {
  const action = e.target.dataset.action;
  if (!action || busy) return;
  const row = rows[e.target.closest('tr').dataset.index];
  if (action === 'runs') return switchView('runs', row);
  if (action === 'detail') return details(row);
  busy = true;
  e.target.disabled = true;
  try {
    if (row.status === 2) {
      await api('/api/cronts/pauseTimer', { app:row.app, timerId:row.id });
      toast('已暂停后续调度，正在执行的回调会继续完成');
    } else {
      await enable(row.app, row.id);
      toast('任务已启用');
    }
  } catch (err) {
    if (token) toast(err.message);
  } finally {
    busy = false;
    load();
  }
};

function showPreset() {
  $$('[data-cron]').forEach(b => b.setAttribute('aria-pressed', b.dataset.cron === $('#cron').value.trim()));
}
function openEditor(sample = false) {
  $('#new-task').reset();
  $('#form-error').textContent = '';
  if (sample) {
    $('#task-name').value = '每分钟测试回调';
    $('#app').value = 'demo';
    $('#url').value = callback;
    $('#payload').value = 'hello';
  }
  showPreset();
  $('#editor').showModal();
  $('#task-name').focus();
}
$('#create').onclick = () => openEditor();
$('#local-url').onclick = () => $('#url').value = callback;
$$('.close').forEach(b => b.onclick = () => b.closest('dialog').close());
$$('[data-cron]').forEach(b => b.onclick = () => { $('#cron').value = b.dataset.cron; showPreset(); });
$('#cron').oninput = showPreset;
$('#editor').oncancel = e => { if (busy) e.preventDefault(); };
$('#new-task').onsubmit = async event => {
  event.preventDefault();
  if (busy) return;
  const app = $('#app').value.trim();
  const name = $('#task-name').value.trim();
  const cron = $('#cron').value.trim();
  const url = $('#url').value.trim();
  const activate = $('#enable').checked;
  const error = $('#form-error');
  if (!app || !name || !/^https?:\/\//i.test(url) || ![5,7].includes(cron.split(/\s+/).length)) {
    error.textContent = '请填写名称、应用、5 段或 7 段 Cron 表达式及 HTTP(S) 地址';
    return;
  }
  error.textContent = '';
  busy = true;
  $$('#editor button').forEach(b => b.disabled = true);
  try {
    const notifyHTTPParam = {method:'POST', url, body:$('#payload').value};
    const result = await api('/api/cronts/createTimer', {app, name, cron, notifyHTTPParam});
    const timerId = result.data.data.timerId;
    let message = '任务已创建，当前为暂停状态';
    if (activate) {
      try {
        await enable(app, timerId);
        message = '任务已创建并启用';
      } catch {
        message = '任务已创建，但启用未确认，请检查列表中的状态';
      }
    }
    if (token) {
      $('#editor').close();
      switchView('timers');
      toast(message);
    }
  } catch (err) {
    error.textContent = err.message;
  } finally {
    busy = false;
    $$('#editor button').forEach(b => b.disabled = false);
  }
};

if (token) start().catch(() => { if (token) signOut('无法验证账号，请重新登录'); });

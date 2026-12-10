/* Mockup of the card of a user (Settings -> Users). Nothing here is application code; the data is invented. */
'use strict';

const MOD = {
  terminal: ['Терминал', 'terminal'], desktop: ['RDP', 'monitor'], assistant: ['Помощник', 'life-buoy'], assistant_view: ['Помощник: просмотр', 'eye'],
  files: ['Файлы', 'folder'], processes: ['Процессы', 'cpu'], services: ['Службы', 'list-checks'], users: ['Пользователи', 'users'],
};
const CONNECT = ['terminal', 'desktop', 'assistant', 'assistant_view'];

const USERS = {
  operator: { name: 'Василий', login: 'vasya', role: 'operator', totp: false, notify: true, created: '10.12.2026', devSection: false,
    folders: [['DevOps', 4]], tags: [], devices: [], modules: ['terminal', 'assistant', 'assistant_view', 'files', 'processes', 'services', 'users'],
    web: [['Home NAS', 'hard-drive']], qs: false, qsTags: [] },
  full: { name: 'Иван Петров', login: 'i.petrov', role: 'operator', totp: true, recovery: 7, notify: true, created: '02.10.2026', devSection: true,
    folders: [['Бухгалтерия', 3], ['Веб', 3]], tags: [['prod', '#e5655f', 4]], devices: ['srv-1c', 'msk-router'], modules: ['terminal', 'desktop', 'files'],
    web: [['1С Веб', 'globe'], ['Grafana', 'chart-line'], ['PostgreSQL', 'cable']], qs: true, qsTags: [] },
  auditor: { name: 'Анна Смирнова', login: 'a.smirnova', role: 'auditor', totp: true, recovery: 10, created: '24.11.2026', devSection: true,
    folders: [['Дата-центр', 7]], tags: [['backup', '#3bb98a', 2]], devices: [], modules: [], web: [], qs: false, qsTags: [] },
  admin: { name: 'Пётр Волков', login: 'p.volkov', role: 'admin', totp: true, recovery: 9, notify: false, created: '01.09.2026' },
  off: { name: 'Мария Вебер', login: 'm.weber', role: 'operator', totp: false, notify: false, created: '15.08.2026', disabled: true, devSection: true,
    folders: [], tags: [], devices: ['db-01'], modules: ['terminal'], web: [], qs: false, qsTags: [] },
  self: { name: 'Администратор', login: 'admin', role: 'admin', totp: true, recovery: 10, notify: false, created: '01.09.2026', self: true },
};
const ROLE = { admin: 'Администратор', operator: 'Оператор', auditor: 'Аудитор' };

const S = { who: 'operator', variant: 'a', platform: 'desktop', theme: 'dark', allDevices: false };
const $ = (s) => document.querySelector(s);
const ic = (n, s = 15, cls = '') => `<svg class="ic ${cls}" width="${s}" height="${s}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONS[n] || ''}</svg>`;
const plural = (n, one, few, many) => { const a = n % 10, b = n % 100; return a === 1 && b !== 11 ? one : a >= 2 && a <= 4 && (b < 12 || b > 14) ? few : many; };
const chip = (text, icon, cls = '') => `<span class="uc-chip ${cls}">${icon ? ic(icon, 12) : ''}${text}</span>`;
const initials = (n) => n.split(/\s+/).map((x) => x[0]).slice(0, 2).join('').toUpperCase();

/* how many devices the person sees (invented: folders, tags and single ones do not overlap here) */
const seen = (u) => u.folders.reduce((a, f) => a + f[1], 0) + u.tags.reduce((a, t) => a + t[2], 0) + u.devices.length;

function stats(u) {
  const d = seen(u);
  const out = [[d, plural(d, 'устройство', 'устройства', 'устройств'), 'devices']];
  if (u.role === 'operator') {
    out.push([u.modules.length, plural(u.modules.length, 'модуль', 'модуля', 'модулей'), 'modules']);
    out.push([u.web.length, plural(u.web.length, 'ресурс', 'ресурса', 'ресурсов'), 'web']);
    out.push([u.qs ? 'Вкл' : 'Нет', 'Quick Support', 'qs']);
  }
  return out;
}

/* one line of the access for each step of the window "Role and access": [step, icon, title, aside, body, warn] */
function accessRows(u) {
  const rows = [];
  const sections = [...(u.role === 'operator' ? [chip('Консоль', 'terminal', 'main')] : []), ...(u.devSection ? [chip('Устройства', 'computer', 'main')] : [])];
  rows.push(['sections', 'layout-grid', 'Разделы', '', `<span class="uc-chips">${sections.join('')}</span>`]);
  const places = [
    ...u.folders.map(([n, c]) => chip(`${n} · ${c}`, 'folder')),
    ...u.tags.map(([n, color, c]) => `<span class="uc-chip" style="--tg:${color}"><s></s>${n} · ${c}</span>`),
    ...u.devices.map((n) => chip(n, 'monitor')),
  ];
  rows.push(['devices', 'computer', 'Устройства', `видно ${seen(u)}`, places.length ? `<span class="uc-chips">${places.join('')}</span>` : '<small class="warn">ничего не выбрано</small>', !places.length]);
  if (u.role !== 'operator') return rows;
  const group = (list, cls) => list.map((m) => chip(MOD[m][0], MOD[m][1], cls)).join('');
  const connect = u.modules.filter((m) => CONNECT.includes(m)), rest = u.modules.filter((m) => !CONNECT.includes(m));
  rows.push(['modules', 'blocks', 'Модули', '', `<span class="uc-chips">${group(connect, 'main')}${group(rest, '')}</span>`, !connect.length]);
  rows.push(['web', 'waypoints', 'Ресурсы', '', u.web.length ? `<span class="uc-chips">${u.web.map(([n, i]) => chip(n, i)).join('')}</span>` : '<small>не выданы</small>']);
  rows.push(['qs', 'life-buoy', 'Quick Support', '', !u.qs ? '<small>выключен</small>' : u.qsTags.length ? '' : '<small class="warn">включён, но тегов нет: ни одного компьютера не видно</small>', u.qs && !u.qsTags.length]);
  return rows;
}
const STEP = { sections: 'Разделы', devices: 'Устройства', modules: 'Модули', web: 'Ресурсы', qs: 'Quick Support' };

/* the shorter line of a row, for the narrow card */
function short(u, step) {
  switch (step) {
    case 'sections': return [u.role === 'operator' ? 'Консоль' : '', u.devSection ? 'Устройства' : ''].filter(Boolean).join(' и ');
    case 'devices': return [`видно ${seen(u)}`, ...u.folders.map((f) => f[0]), ...u.tags.map((t) => `тег ${t[0]}`), u.devices.length ? `отдельно ${u.devices.length}` : ''].filter(Boolean).join(' · ');
    case 'modules': return u.modules.map((m) => MOD[m][0]).join(', ') || 'не выбраны';
    case 'web': return u.web.map((w) => w[0]).join(', ') || 'не выданы';
    default: return !u.qs ? 'выключен' : u.qsTags.length ? 'включён' : 'включён, но тегов нет';
  }
}

const full = () => `<div class="uc-full">${ic('shield-check', 30)}<b>Полный доступ</b><small>Все устройства, ресурсы и модули, пользователи и настройки сервера. Выбирать здесь нечего: чтобы ограничить, смените роль.</small></div>`;
const badges = (u) => `<span class="badge ${u.role === 'admin' ? 'b-info' : 'b-mute'}">${ROLE[u.role]}</span>${u.self ? '<span class="badge b-info">это вы</span>' : ''}${u.disabled ? '<span class="badge b-warn">отключён</span>' : ''}`;
const sw = (on, label) => `<button class="m-sw" role="switch" aria-checked="${on}" aria-label="${label}" data-act="notify"></button>`;

function security(u) {
  if (u.self) return `<div class="uc-note">${ic('info')}<span>Свой пароль, двухфакторный вход и уведомление меняются в «Настройки → Профиль».</span></div>`;
  const totp = u.totp ? `Включён · кодов восстановления: ${u.recovery}` : 'Пользователь его не включил';
  return `<div>
    <div class="uc-set"><div class="l"><span>Пароль</span><button class="btn sm" data-act="say" data-v="Окно нового пароля">${ic('key-round', 13)}Сбросить</button></div><small>Новый пароль задаёт администратор, сессии пользователя завершатся.</small></div>
    <div class="uc-set"><div class="l"><span>Двухфакторный вход</span>${u.totp ? '<button class="btn sm" data-act="say" data-v="Подтверждение сброса 2FA">Сбросить</button>' : '<span class="badge b-warn">выключен</span>'}</div><small>${totp}</small></div>
    ${u.role === 'auditor' ? '' : `<div class="uc-set"><div class="l"><span>Уведомление на компьютере</span>${sw(u.notify, 'Уведомление на компьютере')}</div><small>Окно «К вам подключены», пока подключён Помощник.</small></div>`}
  </div>`;
}
const account = (u) => (u.self ? '' : `<div class="uc-block">
  <button class="btn" data-act="say" data-v="${u.disabled ? 'Учётная запись включена' : 'Подтверждение: сеансы и подключения закроются сразу'}">${ic(u.disabled ? 'lock-open' : 'lock', 14)}${u.disabled ? 'Включить' : 'Отключить'}</button>
  <button class="btn danger" data-act="say" data-v="Подтверждение удаления">${ic('trash-2', 14)}Удалить пользователя</button></div>`);
const offNote = (u) => (u.disabled ? `<div class="uc-note warn">${ic('lock')}<span>Учётная запись отключена: войти нельзя. Роль и доступ сохранены.</span></div>` : '');
const head = (u) => `<div class="uc-head"><span class="uc-av ${u.disabled ? 'off' : ''}">${initials(u.name)}</span>
  <div class="uc-who"><h2>${u.name}${badges(u)}</h2><small><span class="mono">${u.login}</span> · создан ${u.created}</small></div>
  <button class="btn icon ghost" aria-label="Закрыть">${ic('x', 15)}</button></div>`;
const editBtn = (u) => (u.self ? '' : `<button class="btn sm primary" data-act="go" data-v="review">${ic('pencil', 13)}Изменить</button>`);

/* A: two columns, the access at the left with its chips, the account at the right */
function cardA(u) {
  const admin = u.role === 'admin';
  const access = admin ? full() : `<div class="uc-stats" style="grid-template-columns:repeat(${Math.min(4, stats(u).length)},minmax(0,1fr))">${stats(u).map(([n, label, step]) => `<button class="uc-stat" data-act="go" data-v="${step}"><b class="${n === 0 || n === 'Нет' ? 'dim' : ''}">${n}</b><span>${label}</span></button>`).join('')}</div>
    <div class="uc-rows">${accessRows(u).map(([step, icon, title, aside, body, warn]) => `<button class="uc-row" data-act="go" data-v="${step}"><span class="uc-ico ${warn ? 'warn' : ''}">${ic(icon, 16)}</span><span class="uc-tx"><b>${title}${aside ? `<em>${aside}</em>` : ''}</b>${body}</span>${ic('chevron-right', 14, 'go')}</button>`).join('')}</div>`;
  return `<div class="uc-win">${head(u)}<div class="uc-body">
    <div class="uc-col">${offNote(u)}<div class="uc-h">Доступ<span class="grow"></span>${editBtn(u)}</div>${access}</div>
    <div class="uc-col uc-side"><div class="uc-h">Вход и безопасность</div>${security(u)}${account(u)}</div>
  </div></div>`;
}

/* B: one narrow column, a line for each step */
function cardB(u) {
  const admin = u.role === 'admin';
  const access = admin ? full() : `<div class="uc-rows">${accessRows(u).map(([step, icon, title, , , warn]) => `<button class="uc-row" data-act="go" data-v="${step}"><span class="uc-ico ${warn ? 'warn' : ''}">${ic(icon, 16)}</span><span class="uc-tx"><b>${title}</b><small class="${warn ? 'warn' : ''}">${short(u, step)}</small></span>${ic('chevron-right', 14, 'go')}</button>`).join('')}</div>`;
  return `<div class="uc-win uc-narrow">${head(u)}<div class="uc-body">
    <div class="uc-col">${offNote(u)}<div class="uc-h">Доступ<span class="grow"></span>${editBtn(u)}</div>${access}</div>
    <div class="uc-col uc-side"><div class="uc-h">Вход и безопасность</div>${security(u)}</div>
  </div>${u.self ? '' : `<div class="uc-foot"><button class="btn" data-act="say" data-v="Подтверждение отключения">${ic(u.disabled ? 'lock-open' : 'lock', 14)}${u.disabled ? 'Включить' : 'Отключить'}</button><span class="grow"></span><button class="btn danger" data-act="say" data-v="Подтверждение удаления">${ic('trash-2', 14)}Удалить</button></div>`}</div>`;
}

/* the phone: one for both variants */
function phoneCard(u) {
  const admin = u.role === 'admin';
  const row = (icon, title, body, act, v, cls = '', go = true) => `<div class="ucp-row ${cls}" data-act="${act}" data-v="${v}"><span class="acc-ico ${cls === 'warn' ? 'warn' : ''}">${ic(icon, 18)}</span><span class="tx"><b>${title}</b>${body}</span>${go ? ic('chevron-right', 14) : ''}</div>`;
  const access = admin ? `<div class="pnote">${ic('shield-check', 16)}<span>Полный доступ: все устройства, ресурсы, модули и настройки.</span></div>`
    : accessRows(u).map(([step, icon, title, aside, body, warn]) => row(icon, `${title}${aside ? ` <small style="display:inline">· ${aside}</small>` : ''}`, body.replace(/<small/g, '<small style="display:block"'), 'go', step, warn ? 'warn' : '')).join('');
  const st = admin ? '' : `<div class="ucp-stats">${stats(u).slice(0, 3).map(([n, label]) => `<div><b>${n}</b><span>${label}</span></div>`).join('')}</div>`;
  const sec = u.self ? `<p class="note2">Свой пароль и двухфакторный вход меняются в «Профиле».</p>` : `
    ${row('key-round', 'Сбросить пароль', '<small>Сессии пользователя завершатся</small>', 'say', 'Окно нового пароля')}
    ${row('shield', 'Двухфакторный вход', `<small>${u.totp ? 'Включён · нажмите, чтобы сбросить' : 'Пользователь его не включил'}</small>`, 'say', u.totp ? 'Подтверждение сброса 2FA' : 'Нечего сбрасывать', '', u.totp)}
    ${u.role === 'auditor' ? '' : `<div class="prow" data-act="notify"><span class="tx"><b>Уведомление на компьютере</b><small>Пока подключён Помощник</small></span><button class="m-sw" role="switch" aria-checked="${u.notify}" aria-label="Уведомление" style="width:46px;height:28px"></button></div>`}
    <div class="cap2">Учётная запись</div>
    ${row(u.disabled ? 'lock-open' : 'lock', u.disabled ? 'Включить' : 'Отключить', `<small>${u.disabled ? 'Вход снова станет возможен' : 'Сеансы закроются сразу'}</small>`, 'say', 'Подтверждение', '', false)}
    ${row('trash-2', 'Удалить', '<small>Сессии завершатся</small>', 'say', 'Подтверждение удаления', 'danger', false)}`;
  return `<div><span class="cap">iPhone и Android</span><div class="phone"><div class="p-status"><span>9:41</span><i></i><span></span></div>
    <div class="ucp-head"><span class="uc-av ${u.disabled ? 'off' : ''}">${initials(u.name)}</span><div style="flex:1;min-width:0"><h2>${u.name}</h2><small><span class="mono">${u.login}</span> · создан ${u.created}</small></div><button class="p-ib" aria-label="Закрыть">${ic('x', 17)}</button></div>
    <div class="ucp-badges">${badges(u)}<span class="badge ${u.totp ? 'b-ok' : 'b-mute'}">${u.totp ? '2FA' : 'без 2FA'}</span></div>
    <div class="p-b">${st}${u.disabled ? `<div class="pnote warn">${ic('lock', 16)}<span>Отключён: войти нельзя. Доступ сохранён.</span></div>` : ''}<div class="cap2">Доступ</div>${access}<div class="cap2">Вход и безопасность</div>${sec}</div>
    <div class="p-f">${u.self || admin ? '<button class="cps">Закрыть</button>' : `<button class="cps">Закрыть</button><button class="cps pr" data-act="go" data-v="review">${ic('pencil', 17)}Изменить</button>`}</div></div></div>`;
}

let toastTimer;
function say(text) {
  $('#toast').textContent = text;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { $('#toast').textContent = ''; }, 2500);
}
function render() {
  const u = USERS[S.who];
  const scroll = $('.p-b')?.scrollTop || 0;
  $('#stage').innerHTML = S.platform === 'phone' ? phoneCard(u) : `<div><span class="cap">Настройки → Пользователи → нажатие на пользователя</span>${S.variant === 'a' ? cardA(u) : cardB(u)}</div>`;
  if ($('.p-b')) $('.p-b').scrollTop = scroll;
  document.querySelectorAll('.mk [data-mk]').forEach((b) => b.setAttribute('aria-pressed', String(S[b.dataset.mk] === b.dataset.v)));
}
document.addEventListener('click', (e) => {
  const mk = e.target.closest('[data-mk]');
  if (mk) {
    S[mk.dataset.mk] = mk.dataset.v;
    if (mk.dataset.mk === 'theme') document.documentElement.dataset.theme = mk.dataset.v;
    render();
    return;
  }
  const el = e.target.closest('[data-act]');
  if (!el) return;
  if (el.dataset.act === 'notify') USERS[S.who].notify = !USERS[S.who].notify;
  else if (el.dataset.act === 'go') say(el.dataset.v === 'review' ? 'Откроется «Роль и доступ» на проверке' : `Откроется «Роль и доступ» на шаге «${STEP[el.dataset.v]}»`);
  else say(el.dataset.v);
  render();
});

const params = new URLSearchParams(location.hash.slice(1));
for (const k of ['who', 'variant', 'platform', 'theme']) if (params.get(k)) S[k] = params.get(k);
document.documentElement.dataset.theme = S.theme;
render();

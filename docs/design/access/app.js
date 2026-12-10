/* Mockup of "Role and access". One draft of one user drives the desktop window, the phone and the view "what the user sees".
   Nothing here is application code; the data is invented. */
'use strict';

/* ---------- sample data ---------- */
const F = (id, name, kids = [], devs = []) => ({ id, name, kids, devs });
const D = (id, name, addr, tags = []) => ({ id, name, addr, tags });
const TREE = [
  F('msk', 'Офис Москва', [
    F('buh', 'Бухгалтерия', [], [D('b1', 'buh-pc-01', '10.1.1.21', ['1c']), D('b2', 'buh-pc-02', '10.1.1.22', ['1c']), D('b3', 'buh-pc-03', '10.1.1.23')]),
    F('srv', 'Серверная', [], [D('s1', 'srv-1c', '10.1.0.11', ['prod', '1c']), D('s2', 'srv-files', '10.1.0.12')]),
  ], [D('r1', 'msk-router', '10.1.0.1')]),
  F('dc', 'Дата-центр', [
    F('db', 'Базы', [], [D('d1', 'db-01', '10.2.0.31', ['prod']), D('d2', 'db-02', '10.2.0.32')]),
    F('web', 'Веб', [], [D('w1', 'web-01', '10.2.0.11', ['prod']), D('w2', 'web-02', '10.2.0.12', ['prod']), D('w3', 'web-03', '10.2.0.13')]),
    F('pve', 'Proxmox', [], [D('p1', 'pve-01', '10.2.0.2'), D('p2', 'pve-02', '10.2.0.3')]),
  ]),
  F('kzn', 'Филиал Казань', [F('kassa', 'Касса')], [D('k1', 'kzn-nas', '10.3.0.5', ['backup']), D('k2', 'kzn-pc-01', '10.3.0.21'), D('k3', 'kzn-pc-02', '10.3.0.22')]),
];
const LOOSE = F('loose', 'Без папки', [], [D('x1', 'backup-01', '192.168.5.9', ['backup']), D('x2', 'test-vm', '192.168.5.40')]);
const TAGS = [{ id: 'prod', name: 'prod', c: '#e5655f' }, { id: '1c', name: '1С', c: '#e0a53a' }, { id: 'backup', name: 'backup', c: '#3bb98a' }];
const WEB = [
  { id: 'g', name: 'Grafana', host: 'db-01', icon: 'chart-line' }, { id: 'c', name: '1С Веб', host: 'srv-1c', icon: 'globe' },
  { id: 'v', name: 'Proxmox VE', host: 'pve-01', icon: 'server' }, { id: 'n', name: 'NAS Казань', host: 'kzn-nas', icon: 'hard-drive' },
  { id: 'q', name: 'PostgreSQL', host: 'db-01', icon: 'cable', tcp: true },
];
const QSTAGS = [{ id: 'cl', name: 'Клиенты', c: '#5a8def' }, { id: 'bh', name: 'Бухгалтерия', c: '#e0a53a' }, { id: 'fl', name: 'Филиал', c: '#3bb98a' }];

/* the modules: [id, name, what it gives, root?] */
const M = {
  terminal: ['Терминал', 'Оболочка root и сниппеты', true], desktop: ['RDP', 'Удалённый рабочий стол Windows', true],
  assistant: ['Помощник', 'Экран и управление компьютером', true], assistant_view: ['Помощник: просмотр', 'Только смотреть экран', false],
  files: ['Файлы', 'Просмотр, правка, загрузка и скачивание', true], processes: ['Процессы', 'Список и завершение', false],
  services: ['Службы', 'Запуск, остановка, перезапуск', false], users: ['Пользователи', 'Локальные учётные записи и сеансы', true],
  logs: ['Логи', 'Журналы устройства', false], apt: ['Обновления', 'Обновления пакетов', false], disk: ['Диск', 'Разделы и очистка', false],
  network: ['Сеть', 'Интерфейсы и их настройка', true], firewall: ['Файрвол', 'Правила и журнал', true],
  security: ['Безопасность', 'Входы по SSH, fail2ban, ключи', true], docker: ['Docker', 'Контейнеры и образы', true], virt: ['Виртуальные машины', 'Proxmox и Hyper-V', true],
};
const CONSOLE_MODS = ['terminal', 'desktop', 'assistant', 'assistant_view', 'files', 'processes', 'services', 'users'];
/* an operator is saved only with at least one way to connect */
const CONNECT = ['terminal', 'desktop', 'assistant', 'assistant_view'];
const MOD_GROUPS_CONSOLE = [
  ['Подключения', ['terminal', 'desktop', 'assistant', 'assistant_view']],
  ['Окна из меню устройства в Консоли', ['files', 'processes', 'services', 'users']],
];
const MOD_GROUPS_ALL = [
  ['Подключения', ['terminal', 'desktop', 'assistant', 'assistant_view']],
  ['Файлы и диск', ['files', 'disk']],
  ['Система', ['services', 'processes', 'logs', 'apt', 'users']],
  ['Сеть и защита', ['network', 'firewall', 'security']],
  ['Приложения', ['docker', 'virt']],
];

const ROLES = {
  admin: ['Администратор', 'Полный доступ, управление сервером'],
  operator: ['Оператор', 'Консоль и, если нужно, Устройства: только выданное'],
  auditor: ['Аудитор', 'Только раздел «Устройства»: обзор и метрики'],
};
const ROLE_HINT = {
  admin: 'Полный доступ ко всему: устройства, ресурсы, пользователи, настройки.',
  operator: 'Подключается и управляет только тем, что выдано ниже. Не меняет настройки, не добавляет и не удаляет устройства, не перезагружает их.',
  auditor: 'Только смотрит раздел «Устройства»: список, обзор и метрики выбранных устройств. Ничего не меняет.',
};
const STEPS = {
  user: 'Пользователь', sections: 'Разделы', devices: 'Устройства', modules: 'Модули', web: 'Ресурсы', qs: 'Quick Support', review: 'Проверка',
};
const FLOW = { admin: ['user'], operator: ['user', 'sections', 'devices', 'modules', 'web', 'qs', 'review'], auditor: ['user', 'devices', 'review'] };

/* ---------- state ---------- */
const emptyAccess = () => ({ devSection: true, folders: [], devices: [], tags: [], modules: [], web: [], qs: false, qsTags: [] });
const clone = (x) => JSON.parse(JSON.stringify(x));
const S = {
  platform: 'desktop', view: 'edit', scenario: 'new',
  u: null, was: null, isNew: true, step: 'user', seen: new Set(['user']),
  open: new Set(), devTab: 'tree', q: '', totalOpen: false,
};
function load(scenario) {
  S.scenario = scenario;
  const base = { name: 'Иван Петров', login: 'i.petrov', role: 'operator', notify: true, a: emptyAccess() };
  S.isNew = scenario === 'new';
  if (scenario === 'edit') Object.assign(base.a, { devSection: false, folders: ['buh'], devices: ['s1'], tags: [], modules: ['terminal', 'desktop', 'assistant', 'files'], web: ['c'], qs: true, qsTags: ['bh'] });
  if (scenario === 'auditor') { base.name = 'Анна Смирнова'; base.login = 'a.smirnova'; base.role = 'auditor'; base.notify = false; Object.assign(base.a, { folders: ['dc'], tags: ['backup'] }); }
  if (scenario === 'admin') { base.name = 'Пётр Волков'; base.login = 'p.volkov'; base.role = 'admin'; }
  S.u = base;
  S.was = clone(base);
  S.step = S.isNew ? 'user' : (base.role === 'admin' ? 'user' : 'review');
  S.seen = new Set(S.isNew ? ['user'] : FLOW[base.role]);
  S.open = new Set(); S.q = ''; S.devTab = 'tree'; S.totalOpen = false;
}

/* ---------- helpers ---------- */
const $ = (s) => document.querySelector(s);
const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
const ic = (n, s = 15, cls = '') => `<svg class="ic ${cls}" width="${s}" height="${s}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONS[n] || ''}</svg>`;
const plural = (n, one, few, many) => { const a = n % 10, b = n % 100; return `${n} ${a === 1 && b !== 11 ? one : a >= 2 && a <= 4 && (b < 12 || b > 14) ? few : many}`; };
const nDev = (n) => plural(n, 'устройство', 'устройства', 'устройств');
const nMod = (n) => plural(n, 'модуль', 'модуля', 'модулей');
const allFolders = () => { const out = []; const walk = (f) => { out.push(f); f.kids.forEach(walk); }; TREE.forEach(walk); out.push(LOOSE); return out; };
const folderById = (id) => allFolders().find((f) => f.id === id);
const under = (f) => [...f.devs, ...f.kids.flatMap(under)];
const kidFolders = (f) => f.kids.flatMap((k) => [k, ...kidFolders(k)]);
const parentChain = (id) => { const find = (list, path) => { for (const f of list) { if (f.id === id) return path; const r = find(f.kids, [...path, f.id]); if (r) return r; } return null; }; return find(TREE, []) || []; };
const allDevices = () => [...TREE.flatMap(under), ...LOOSE.devs];
const folderOf = (devId) => allFolders().find((f) => f.devs.some((d) => d.id === devId));

/* a folder is granted by itself or by a folder above it */
const granted = (id) => S.u.a.folders.includes(id) || parentChain(id).some((p) => S.u.a.folders.includes(p));
const byFolder = (d) => { const f = folderOf(d.id); return f.id !== 'loose' && granted(f.id); };
const byTag = (d) => d.tags.find((t) => S.u.a.tags.includes(t));
const visible = () => allDevices().filter((d) => byFolder(d) || byTag(d) || S.u.a.devices.includes(d.id));

const effModules = () => (S.u.role !== 'operator' ? [] : S.u.a.modules.filter((m) => S.u.a.devSection || CONSOLE_MODS.includes(m)));
const droppedModules = () => (S.u.a.devSection ? [] : S.u.a.modules.filter((m) => !CONSOLE_MODS.includes(m)));
const noConnect = () => S.u.role === 'operator' && !S.u.a.modules.some((m) => CONNECT.includes(m));
const NO_CONNECT = 'Выберите хотя бы один тип подключения: Терминал, RDP, Помощник или Помощник: просмотр.';
const rootModules = () => effModules().filter((m) => M[m][2]);

/* what a step holds, in one line, and whether it needs a look */
function summary(step) {
  const u = S.u, a = u.a;
  switch (step) {
    case 'user': return [`${ROLES[u.role][0]}${u.login ? ' · ' + u.login : ''}`, false];
    case 'sections': return [a.devSection ? 'Консоль и Устройства' : 'Только Консоль', false];
    case 'devices': {
      const n = visible().length;
      if (!n && !a.folders.length) return ['ничего не выбрано', true];
      const how = [a.folders.length && plural(a.folders.length, 'папка', 'папки', 'папок'), a.devices.length && `${a.devices.length} отдельно`, a.tags.length && plural(a.tags.length, 'тег', 'тега', 'тегов')].filter(Boolean).join(', ');
      return [`${nDev(n)}${how ? ' · ' + how : ''}`, false];
    }
    case 'modules': { if (noConnect()) return ['нужен тип подключения', true]; const m = effModules(); return m.length ? [m.map((x) => M[x][0]).slice(0, 3).join(', ') + (m.length > 3 ? ` и ещё ${m.length - 3}` : ''), false] : ['ничего не выбрано', true]; }
    case 'web': return [a.web.length ? plural(a.web.length, 'ресурс', 'ресурса', 'ресурсов') : 'не выданы', false];
    case 'qs': if (!a.qs) return ['выключен', false];
      return a.qsTags.length ? [`включён · ${plural(a.qsTags.length, 'тег', 'тега', 'тегов')}`, false] : ['включён, но тегов нет', true];
    default: return ['что получит пользователь', false];
  }
}
function warnings() {
  const u = S.u, a = u.a, out = [];
  if (u.role === 'admin') return out;
  if (noConnect()) out.push(['modules', NO_CONNECT, true]);
  if (!visible().length && !(u.role === 'operator' && (a.web.length || (a.qs && a.qsTags.length)))) out.push(['devices', 'Не выбрано ни одного устройства: пользователь увидит пустой список.']);
  if (u.role === 'operator') {
    if (a.qs && !a.qsTags.length) out.push(['qs', 'Quick Support включён без тегов: ни одного компьютера не будет видно.']);
  }
  return out;
}
function changed(step) {
  if (S.isNew) return false;
  const a = S.u.a, b = S.was.a, same = (x, y) => JSON.stringify([...x].sort()) === JSON.stringify([...y].sort());
  switch (step) {
    case 'user': return S.u.name !== S.was.name || S.u.role !== S.was.role || S.u.notify !== S.was.notify;
    case 'sections': return a.devSection !== b.devSection;
    case 'devices': return !same(a.folders, b.folders) || !same(a.devices, b.devices) || !same(a.tags, b.tags);
    case 'modules': return !same(a.modules, b.modules);
    case 'web': return !same(a.web, b.web);
    case 'qs': return a.qs !== b.qs || !same(a.qsTags, b.qsTags);
    default: return false;
  }
}
const flow = () => FLOW[S.u.role];
const anyChange = () => flow().some(changed);

/* ---------- the tree of folders and devices (shared by desktop and phone) ---------- */
function treeRows() {
  const q = S.q.trim().toLowerCase();
  const hit = (d) => !q || d.name.toLowerCase().includes(q) || d.addr.includes(q);
  const rows = [];
  const walk = (f, depth) => {
    const nameHit = q && f.name.toLowerCase().includes(q);
    if (q && !nameHit && !under(f).some(hit) && !kidFolders(f).some((k) => k.name.toLowerCase().includes(q))) return;
    const open = q ? true : S.open.has(f.id);
    rows.push({ f, depth, open });
    if (!open) return;
    f.kids.forEach((k) => walk(k, depth + 1)); /* subfolders first, in the order of the folders; then the devices by name */
    [...f.devs].sort((x, y) => x.name.localeCompare(y.name)).filter((d) => nameHit || hit(d)).forEach((d) => rows.push({ d, depth: depth + 1 }));
  };
  TREE.forEach((f) => walk(f, 0));
  walk(LOOSE, 0);
  return rows;
}
function folderState(f) {
  const all = under(f);
  const seen = new Set(visible().map((d) => d.id));
  const n = all.filter((d) => seen.has(d.id)).length;
  const self = f.id !== 'loose' && S.u.a.folders.includes(f.id);
  const inherited = f.id !== 'loose' && parentChain(f.id).some((p) => S.u.a.folders.includes(p));
  const whole = self || inherited || (f.id === 'loose' && all.length > 0 && all.every((d) => S.u.a.devices.includes(d.id)));
  return { n, total: all.length, whole, inherited, mix: !whole && (n > 0 || kidFolders(f).some((k) => S.u.a.folders.includes(k.id))) };
}
function toggleFolder(id) {
  const a = S.u.a, f = folderById(id);
  if (id === 'loose') { /* "no folder" is not a folder: it picks the devices that are there now */
    const all = f.devs.every((d) => a.devices.includes(d.id));
    a.devices = a.devices.filter((x) => !f.devs.some((d) => d.id === x));
    if (!all) a.devices.push(...f.devs.map((d) => d.id));
    return;
  }
  if (a.folders.includes(id)) { a.folders = a.folders.filter((x) => x !== id); return; }
  const inside = new Set(kidFolders(f).map((k) => k.id));
  const devs = new Set(under(f).map((d) => d.id));
  a.folders = [...a.folders.filter((x) => !inside.has(x)), id]; /* the folder covers them */
  a.devices = a.devices.filter((x) => !devs.has(x));
}
const toggle = (list, v) => { const i = list.indexOf(v); if (i < 0) list.push(v); else list.splice(i, 1); };

/* ---------- desktop ---------- */
const check = (on, mix, dis, attr) => `<input type="checkbox" ${on ? 'checked' : ''} ${dis ? 'disabled' : ''} data-mix="${mix ? 1 : 0}" ${attr}>`;
function dUser() {
  const u = S.u;
  return `<div class="two"><label class="fl"><span>Имя (как человека зовут)</span><span class="field"><input value="${esc(u.name)}" data-in="name"></span></label>
    <label class="fl"><span>Логин</span><span class="field"><input value="${esc(u.login)}" data-in="login" ${S.isNew ? '' : 'disabled'}></span></label></div>
    ${S.isNew ? '<label class="fl"><span>Пароль (не короче 12 символов)</span><span class="field"><input type="password" value="mockupmockup1"></span></label>' : ''}
    <div class="h5">Роль</div>
    <div class="roles">${Object.entries(ROLES).map(([r, [t, h]]) => `<button class="optc" aria-pressed="${u.role === r}" data-act="role" data-v="${r}"><b>${t}</b><small>${h}</small></button>`).join('')}</div>
    <p class="dim">${ROLE_HINT[u.role]}</p>
    ${!S.isNew && u.role !== S.was.role && u.role !== 'operator' && S.was.role === 'operator' ? `<div class="info warn">${ic('triangle-alert')}<span>При сохранении будут сняты модули, ресурсы и Quick Support.</span></div>` : ''}
    ${u.role !== 'auditor' ? `<label class="ck">${check(u.notify, false, false, 'data-act="notify"')}<span>Уведомление на компьютере<br><span class="dim">Окно «К вам подключены» на экране Windows, пока пользователь подключён через Помощника</span></span></label>` : ''}`;
}
function dSections() {
  const a = S.u.a;
  const li = (i, t) => `<li>${ic(i, 14)}<span>${t}</span></li>`;
  return `<div class="sects">
    <div class="sect on"><div class="sect-h">${ic('terminal', 17)}<b>Консоль</b><span class="grow"></span><span class="badge b-mute">всегда</span></div>
      <p>Подключения к выданным устройствам из дерева папок.</p>
      <ul>${li('terminal', 'Терминал, RDP, Помощник')}${li('waypoints', 'Выданные ресурсы')}${li('life-buoy', 'Компьютеры Quick Support')}${li('star', 'Избранное')}</ul></div>
    <div class="sect ${a.devSection ? 'on' : ''}"><div class="sect-h">${ic('computer', 17)}<b>Устройства</b><span class="grow"></span><button class="m-sw" role="switch" aria-checked="${a.devSection}" aria-label="Раздел «Устройства»" data-act="devsec"></button></div>
      <p>Список устройств и страница каждого устройства.</p>
      <ul>${li('chart-line', 'Обзор и метрики')}${li('layout-grid', 'Вкладки выданных модулей')}${li('arrow-up', 'Пункт «Открыть страницу устройства»')}</ul></div>
  </div>
  <div class="h5">Верхняя панель пользователя</div>
  <div class="topprev"><b>Linager</b><span class="on">${ic('terminal', 14)}Консоль</span>${a.devSection ? `<span>${ic('computer', 14)}Устройства</span>` : ''}</div>
  <div class="info">${ic('info')}<span>Раздел «Ресурсы» (добавление и правка) есть только у администратора. Выданные ресурсы оператор открывает в Консоли.</span></div>`;
}
function dTree() {
  const rows = treeRows();
  if (!rows.length) return '<div class="info">Ничего не найдено</div>';
  return `<div class="box">${rows.map((r) => {
    if (r.f) {
      const f = r.f, st = folderState(f);
      const note = st.whole ? 'вся папка, и новые в ней' : st.n ? `видно ${st.n} из ${st.total}` : '';
      return `<div class="tr f" style="padding-left:${8 + r.depth * 22}px" data-act="open" data-v="${f.id}">
        <button class="twb" aria-label="Развернуть">${ic(r.open ? 'chevron-down' : 'chevron-right', 14)}</button>
        ${check(st.whole, st.mix, st.inherited, `data-act="folder" data-v="${f.id}"`)}${ic(r.open ? 'folder-open' : 'folder', 14, 'fi')}
        <span class="nm">${f.name}</span><span class="meta">${st.total ? nDev(st.total) : 'пусто'}</span><span class="grow"></span><span class="picked-n">${note}</span></div>`;
    }
    const d = r.d, bf = byFolder(d), bt = byTag(d), own = S.u.a.devices.includes(d.id);
    return `<div class="tr ${bf || bt ? 'inh' : ''}" style="padding-left:${34 + r.depth * 22}px" data-act="dev" data-v="${d.id}">
      ${check(bf || bt || own, false, bf || !!bt, `data-act="dev" data-v="${d.id}"`)}${ic('monitor', 14, 'fi')}<span class="nm">${d.name}</span><span class="meta mono">${d.addr}</span><span class="grow"></span>
      ${bf ? '<span class="why">по папке</span>' : bt ? `<span class="why">${ic('tag', 11)}${TAGS.find((t) => t.id === bt).name}</span>` : ''}</div>`;
  }).join('')}</div>`;
}
const tagChips = (list, sel, act, count) => `<div class="tags">${list.map((t) => `<button class="tg2" style="--tg:${t.c}" aria-pressed="${sel.includes(t.id)}" data-act="${act}" data-v="${t.id}"><s></s>${t.name}${count ? `<em>${count(t)}</em>` : ''}${sel.includes(t.id) ? ic('check', 13) : ''}</button>`).join('')}</div>`;
const tagCount = (t) => allDevices().filter((d) => d.tags.includes(t.id)).length;
function dDevices() {
  const a = S.u.a, v = visible();
  const n = a.folders.length + a.devices.length;
  return `<div class="tbar2"><span class="seg"><button aria-pressed="${S.devTab === 'tree'}" data-act="devtab" data-v="tree">${ic('folder', 14)}Папки и устройства${n ? ` · ${n}` : ''}</button><button aria-pressed="${S.devTab === 'tags'}" data-act="devtab" data-v="tags">${ic('tag', 14)}Теги${a.tags.length ? ` · ${a.tags.length}` : ''}</button></span><span class="grow"></span>
    ${S.devTab === 'tree' ? `<span class="field">${ic('search', 14)}<input placeholder="Найти устройство" value="${esc(S.q)}" data-in="q"></span><button class="btn icon" title="Развернуть всё" data-act="expand">${ic('chevrons-up-down', 14)}</button><button class="btn icon" title="Свернуть всё" data-act="collapse">${ic('chevrons-down-up', 14)}</button>` : ''}</div>
    ${S.devTab === 'tree' ? dTree() : `${tagChips(TAGS, a.tags, 'tag', tagCount)}<p class="dim">Видны все устройства с выбранным тегом, и те, что получат его позже. Теги добавляются к папкам и отдельным устройствам.</p>`}
    <div class="total"><button data-act="total">${ic('eye', 14)}<span>Пользователь увидит <b>${nDev(v.length)}</b> из ${allDevices().length}</span><span class="grow"></span>${ic(S.totalOpen ? 'chevron-up' : 'chevron-down', 14)}</button>
    ${S.totalOpen ? `<div class="list">${v.map((d) => `<span class="chip2">${d.name}</span>`).join('') || '<span class="dim">пусто</span>'}</div>` : ''}</div>`;
}
function dModules() {
  const a = S.u.a;
  const groups = a.devSection ? MOD_GROUPS_ALL : MOD_GROUPS_CONSOLE;
  const col = (list) => list.map(([title, mods]) => `<div class="mgrp ${title === 'Подключения' && noConnect() ? 'need' : ''}"><div class="h5">${title}${title === 'Подключения' ? `<span class="req">нужен хотя бы один</span>` : ''}<span class="grow"></span><button class="btn xs" title="Отметить или снять группу" data-act="grp" data-v="${mods.join(',')}">${ic('list-checks', 13)}</button></div><div class="box">${mods.map((m) => `<label class="mod">${check(a.modules.includes(m), false, false, `data-act="mod" data-v="${m}"`)}<span class="tx"><b>${M[m][0]}</b><small>${M[m][1]}</small></span>${M[m][2] ? '<span class="badge b-warn">как root</span>' : ''}</label>`).join('')}</div></div>`).join('');
  const half = a.devSection ? 3 : 1;
  const hidden = Object.keys(M).filter((m) => !CONSOLE_MODS.includes(m));
  return `${noConnect() ? `<div class="info warn">${ic('triangle-alert')}<span>${NO_CONNECT}</span></div>` : ''}<div class="mods"><div class="mgrp" style="gap:12px">${col(groups.slice(0, half))}</div><div class="mgrp" style="gap:12px">${col(groups.slice(half))}</div></div>
    ${!a.devSection ? `<div class="info">${ic('info')}<span class="grow">Только на странице устройства: ${hidden.map((m) => M[m][0]).join(', ')}. Раздел «Устройства» выключен, поэтому они не предлагаются${droppedModules().length ? ` (отмеченные раньше будут сняты: ${droppedModules().map((m) => M[m][0]).join(', ')})` : ''}.</span><button class="btn sm" data-act="go" data-v="sections">К разделам</button></div>` : ''}
    ${rootModules().length ? `<div class="info warn">${ic('triangle-alert')}<span>Модули «как root» дают на устройстве почти всё. Выдавайте их только тем, кому доверяете как администратору.</span></div>` : ''}`;
}
function dWeb() {
  const a = S.u.a;
  return `<div class="box">${WEB.map((w) => `<div class="tr" data-act="web" data-v="${w.id}">${check(a.web.includes(w.id), false, false, `data-act="web" data-v="${w.id}"`)}${ic(w.icon, 14, 'fi')}<span class="nm">${w.name}</span>${w.tcp ? '<span class="badge b-info">TCP</span>' : ''}<span class="grow"></span><span class="meta">через ${w.host}</span></div>`).join('')}</div>
    <div class="info">${ic('info')}<span>Доступ к ресурсу не зависит от доступа к его устройству. Ресурсы появятся в Консоли, в режиме «Ресурсы».</span></div>`;
}
function dQS() {
  const a = S.u.a;
  return `<div class="box"><div class="tr" style="min-height:52px" data-act="qs"><span class="two-l" style="display:grid"><span>Доступ к Quick Support</span><span class="meta">Помощник и диспетчер; терминал и файлы, если человек за компьютером их разрешил</span></span><span class="grow"></span><button class="m-sw" role="switch" aria-checked="${a.qs}" aria-label="Quick Support"></button></div></div>
    ${a.qs ? `<div class="h5">Какие компьютеры: теги Quick Support</div>${tagChips(QSTAGS, a.qsTags, 'qstag')}
    ${a.qsTags.length ? '' : `<div class="info warn">${ic('triangle-alert')}<span>Без тегов оператор не увидит ни одного компьютера.</span></div>`}
    <div class="info">${ic('info')}<span>Компьютеры Quick Support видны в Консоли, в режиме «Помощник». Раздел «Устройства» для них не нужен.</span></div>` : ''}`;
}
function reviewValue(step) {
  const a = S.u.a;
  const chips = (list) => list.map((x) => `<span class="chip2">${x}</span>`).join('') || '<span class="dim">нет</span>';
  switch (step) {
    case 'user': return `<span class="chip2">${ic('user', 12)}${esc(S.u.name)}</span><span class="badge ${S.u.role === 'admin' ? 'b-info' : 'b-mute'}">${ROLES[S.u.role][0]}</span>${S.u.notify && S.u.role !== 'auditor' ? '<span class="chip2">уведомление на компьютере</span>' : ''}`;
    case 'sections': return chips(['Консоль', ...(a.devSection ? ['Устройства'] : [])]);
    case 'devices': return chips([
      ...a.folders.map((id) => `${ic('folder', 12)}${folderById(id).name}`),
      ...a.tags.map((id) => `${ic('tag', 12)}${TAGS.find((t) => t.id === id).name}`),
      ...a.devices.map((id) => `${ic('monitor', 12)}${allDevices().find((d) => d.id === id).name}`),
    ]) + `<span class="was">Итого видно: ${nDev(visible().length)}</span>`;
    case 'modules': return chips(effModules().map((m) => M[m][0] + (M[m][2] ? ' · root' : '')));
    case 'web': return chips(a.web.map((id) => WEB.find((w) => w.id === id).name));
    case 'qs': return a.qs ? chips(['включён', ...a.qsTags.map((id) => `${ic('tag', 12)}${QSTAGS.find((t) => t.id === id).name}`)]) : '<span class="dim">выключен</span>';
    default: return '';
  }
}
function dReview() {
  const w = warnings();
  return `${w.map(([s, t, stop]) => `<div class="info ${stop ? 'crit' : 'warn'}">${ic(stop ? 'circle-alert' : 'triangle-alert')}<span class="grow">${t}</span><button class="btn sm" data-act="go" data-v="${s}">Исправить</button></div>`).join('')}
    <dl class="box" style="margin:0">${flow().filter((s) => s !== 'review').map((s) => `<div class="rv"><dt>${STEPS[s]}</dt><dd>${reviewValue(s)}</dd><button class="btn xs" title="Изменить" data-act="go" data-v="${s}">${ic('pencil', 13)}</button></div>`).join('')}</dl>`;
}
const HEADS = {
  user: ['Пользователь и роль', 'Роль определяет, какие шаги будут дальше.'],
  sections: ['Какие разделы открыть', 'Консоль есть у оператора всегда. Раздел «Устройства» включается отдельно.'],
  devices: ['Какие устройства', 'Папка даёт всё, что в ней и во вложенных папках, в том числе добавленное позже.'],
  modules: ['Что можно делать на этих устройствах', 'Набор зависит от разделов. Модули действуют сразу на всех выданных устройствах.'],
  web: ['Какие ресурсы выдать', 'Веб-ресурсы и TCP-туннели.'],
  qs: ['Quick Support', 'Разовые подключения к компьютерам, где запустили Quick Support.'],
  review: ['Проверка', 'Что получит пользователь. Любую строку можно изменить.'],
};
const BODY = { user: dUser, sections: dSections, devices: dDevices, modules: dModules, web: dWeb, qs: dQS, review: dReview };
function desktop() {
  const f = flow(), i = f.indexOf(S.step);
  const single = f.length === 1;
  const rail = f.map((s, n) => {
    const [text, bad] = summary(s);
    const seen = !S.isNew || S.seen.has(s);
    const cls = [S.step === s ? 'on' : '', seen && s !== S.step && s !== 'review' ? (bad ? 'bad' : 'done') : ''].join(' ');
    const mark = cls.includes('done') ? ic('check', 12) : cls.includes('bad') ? '!' : n + 1;
    return `<button class="st ${cls}" ${seen ? '' : 'disabled'} data-act="go" data-v="${s}"><i>${mark}</i><span><b>${STEPS[s]}</b><small>${seen ? esc(text) : ''}</small></span>${changed(s) ? '<span class="dot-ch"></span>' : ''}</button>`;
  }).join('');
  const [h, p] = HEADS[S.step];
  const canSave = (S.isNew || anyChange()) && !noConnect();
  const stuck = noConnect() && (S.step === 'modules' || S.step === 'review');
  const foot = S.isNew && !single
    ? `${i > 0 ? `<button class="btn" data-act="back">Назад</button>` : ''}${S.step === 'review' ? `<button class="btn primary" data-act="save" ${noConnect() ? 'disabled' : ''}>${ic('user-plus', 14)}Создать</button>` : `<button class="btn primary" data-act="next" ${stuck ? 'disabled' : ''}>Далее${ic('chevron-right', 14)}</button>`}`
    : `<button class="btn primary" data-act="save" ${canSave ? '' : 'disabled'}>${S.isNew ? 'Создать' : 'Сохранить'}</button>`;
  return `<div><span class="cap">Настройки → Пользователи → ${S.isNew ? 'Добавить пользователя' : 'карточка пользователя → «Изменить»'}</span>
  <div class="dwin"><div class="d-head"><span class="av">${esc((S.u.name || '?').split(/\s+/).map((x) => x[0]).slice(0, 2).join(''))}</span><div style="flex:1"><h2>${S.isNew ? 'Новый пользователь' : 'Роль и доступ'}</h2><small>${esc(S.u.name)} · ${esc(S.u.login)}</small></div><button class="btn xs" aria-label="Закрыть">${ic('x', 15)}</button></div>
    <div class="d-main" ${single ? 'style="grid-template-columns:1fr"' : ''}>${single ? '' : `<nav class="rail">${rail}${S.isNew ? '' : '<div class="rleg"><span></span>изменено, не сохранено</div>'}</nav>`}
      <section class="pane"><div class="pane-h"><h3>${h}</h3><p>${p}</p></div><div class="pane-b">${BODY[S.step]()}</div></section></div>
    <div class="d-foot"><span class="dsum ${noConnect() && !S.isNew || stuck ? 'bad' : ''}">${noConnect() && !S.isNew || stuck ? 'Не выбран тип подключения' : S.u.role === 'admin' ? 'Все устройства, ресурсы и настройки' : `${nDev(visible().length)}${S.u.role === 'operator' ? ' · ' + nMod(effModules().length) : ''}`}</span><span class="grow"></span><button class="btn" data-act="reset">Отмена</button>${foot}</div>
  </div></div>`;
}

/* ---------- phone ---------- */
const pbox = (on, mix, dis, attr = '') => `<span class="box2 ${on ? 'on' : mix ? 'mix' : ''} ${dis ? 'dis' : ''}" ${attr}>${on ? ic('check', 14) : mix ? ic('minus', 14) : ''}</span>`;
const pnote = (text, warn) => `<div class="pnote ${warn ? 'warn' : ''}">${ic(warn ? 'triangle-alert' : 'info', 16)}<span>${text}</span></div>`;
const prow = (title, sub, on, act, v, extra = '') => `<div class="prow" data-act="${act}" data-v="${v}">${pbox(on)}<span class="tx"><b>${title}</b>${sub ? `<small>${sub}</small>` : ''}</span>${extra}</div>`;
const sw = (on, act) => `<button class="m-sw" role="switch" aria-checked="${on}" data-act="${act}" style="width:46px;height:28px;${''}"></button>`;
const PICON = { user: 'user', sections: 'layout-grid', devices: 'computer', modules: 'blocks', web: 'waypoints', qs: 'life-buoy' };
function pUser() {
  const u = S.u;
  const field = (t, v) => `<div class="pfield"><span>${t}</span><div>${esc(v)}</div></div>`;
  return `${field('Имя', u.name)}${field('Логин', u.login)}${S.isNew ? field('Пароль', '••••••••••••') : ''}
    <div class="cap2">Роль</div>${Object.entries(ROLES).map(([r, [t, h]]) => `<button class="card2 ${u.role === r ? 'on' : ''}" data-act="role" data-v="${r}"><b>${t}</b><small>${h}</small></button>`).join('')}
    <p class="note2">${ROLE_HINT[u.role]}</p>
    ${u.role !== 'auditor' ? `<div class="prow" data-act="notify"><span class="tx"><b>Уведомление на компьютере</b><small>Окно «К вам подключены», пока подключён Помощник</small></span>${sw(u.notify, 'notify')}</div>` : ''}`;
}
function pSections() {
  const a = S.u.a;
  return `<div class="prow" style="min-height:64px"><span class="acc-ico">${ic('terminal', 18)}</span><span class="tx"><b>Консоль</b><small>Терминал, RDP, Помощник, ресурсы, Quick Support</small></span><span class="pbadge">всегда</span></div>
    <div class="prow" style="min-height:64px" data-act="devsec"><span class="acc-ico">${ic('computer', 18)}</span><span class="tx"><b>Устройства</b><small>Список, страница устройства, обзор и метрики</small></span>${sw(a.devSection, 'devsec')}</div>
    ${pnote(a.devSection ? 'В меню устройства есть «Страница устройства».' : 'Пункта «Страница устройства» не будет ни в одном меню.')}
    <p class="note2">Раздел «Ресурсы» есть только у администратора. Выданные ресурсы оператор открывает в Консоли.</p>`;
}
function pDevices() {
  const a = S.u.a;
  const rows = treeRows().map((r) => {
    if (r.f) {
      const f = r.f, st = folderState(f);
      const sub = st.whole ? 'вся папка, и новые в ней' : st.n ? `видно ${st.n} из ${st.total}` : st.total ? nDev(st.total) : 'пусто';
      return `<div class="prow ptree f" style="padding-left:${10 + r.depth * 20}px" data-act="open" data-v="${f.id}"><button class="twb" aria-label="Развернуть">${ic(r.open ? 'chevron-down' : 'chevron-right', 17)}</button>
        <span class="tx"><b>${f.name}</b><small class="${st.whole || st.n ? 'hl' : ''}">${sub}</small></span>${pbox(st.whole, st.mix, st.inherited, `data-act="folder" data-v="${f.id}"`)}</div>`;
    }
    const d = r.d, bf = byFolder(d), bt = byTag(d), own = a.devices.includes(d.id);
    return `<div class="prow ptree" style="padding-left:${46 + r.depth * 20}px" data-act="dev" data-v="${d.id}"><span class="tx"><b>${d.name}</b><small class="${bt && !bf ? 'hl' : ''}">${bf ? 'по папке' : bt ? 'по тегу «' + TAGS.find((t) => t.id === bt).name + '»' : d.addr}</small></span>${pbox(bf || !!bt || own, false, bf || !!bt)}</div>`;
  }).join('');
  return `<div class="pseg"><button aria-pressed="${S.devTab === 'tree'}" data-act="devtab" data-v="tree">Папки и устройства</button><button aria-pressed="${S.devTab === 'tags'}" data-act="devtab" data-v="tags">Теги${a.tags.length ? ` · ${a.tags.length}` : ''}</button></div>
    ${S.devTab === 'tree' ? `<div class="psearch">${ic('search', 15)}<input placeholder="Найти устройство" value="${esc(S.q)}" data-in="q"></div>${rows || '<p class="note2">Ничего не найдено</p>'}`
      : `${tagChips(TAGS, a.tags, 'tag', tagCount)}<p class="note2">Видны все устройства с выбранным тегом, и те, что получат его позже.</p>`}`;
}
function pModules() {
  const a = S.u.a;
  const groups = a.devSection ? MOD_GROUPS_ALL : MOD_GROUPS_CONSOLE;
  return `${noConnect() ? pnote(NO_CONNECT, true) : ''}${groups.map(([title, mods]) => `<div class="cap2">${title}${title === 'Подключения' ? '<span class="req">нужен хотя бы один</span>' : ''}</div>${mods.map((m) => prow(M[m][0], M[m][2] ? 'доступ как root' : M[m][1], a.modules.includes(m), 'mod', m)).join('')}`).join('')}
    ${!a.devSection ? pnote('Остальные модули (диск, сеть, файрвол, Docker и другие) есть только на странице устройства: включите раздел «Устройства».') : ''}
    ${rootModules().length ? pnote('Модули «как root» дают на устройстве почти всё.', true) : ''}`;
}
const pWeb = () => `<p class="note2">Доступ к ресурсу не зависит от доступа к его устройству.</p>${WEB.map((w) => prow(w.name, `${w.tcp ? 'TCP · ' : ''}через ${w.host}`, S.u.a.web.includes(w.id), 'web', w.id)).join('')}`;
function pQS() {
  const a = S.u.a;
  return `<div class="prow" style="min-height:64px" data-act="qs"><span class="tx"><b>Доступ к Quick Support</b><small>Помощник и диспетчер; терминал и файлы, если человек их разрешил</small></span>${sw(a.qs, 'qs')}</div>
    ${a.qs ? `<div class="cap2">Теги Quick Support</div>${tagChips(QSTAGS, a.qsTags, 'qstag')}${a.qsTags.length ? '' : pnote('Без тегов оператор не увидит ни одного компьютера.', true)}` : ''}`;
}
function pReview() {
  const w = warnings();
  return `${w.map(([s, t, stop]) => `<div class="pnote ${stop ? 'crit' : 'warn'}" data-act="go" data-v="${s}">${ic(stop ? 'circle-alert' : 'triangle-alert', 16)}<span style="flex:1">${t}</span>${ic('chevron-right', 14)}</div>`).join('')}
    ${flow().filter((s) => s !== 'review').map((s) => {
      const [text, bad] = summary(s);
      return `<div class="prow" style="min-height:56px" data-act="go" data-v="${s}"><span class="acc-ico ${bad ? 'warn' : ''}">${ic(PICON[s], 18)}</span><span class="tx"><b>${STEPS[s]}</b><small class="${bad ? 'wt' : ''}">${esc(text)}</small></span>${changed(s) ? '<span class="dot-ch" style="position:static"></span>' : ''}${ic('chevron-right', 14)}</div>`;
    }).join('')}`;
}
const PBODY = { user: pUser, sections: pSections, devices: pDevices, modules: pModules, web: pWeb, qs: pQS, review: pReview };
const PTITLE = { user: 'Пользователь', sections: 'Разделы', devices: 'Устройства', modules: 'Модули', web: 'Ресурсы', qs: 'Quick Support', review: 'Проверка' };
function phone() {
  const f = flow(), i = f.indexOf(S.step), single = f.length === 1;
  const wizard = S.isNew && !single;
  const hub = !S.isNew && S.step === 'review';
  const off = noConnect() && (S.step === 'modules' || S.step === 'review') ? 'disabled' : '';
  const sub = !S.isNew && S.step !== 'review' && !single;
  const title = hub ? 'Роль и доступ' : PTITLE[S.step];
  const total = ['devices', 'modules'].includes(S.step) ? `<div class="ptotal"><span>Увидит <b>${nDev(visible().length)}</b>${S.u.role === 'operator' ? ` · ${nMod(effModules().length)}` : ''}</span></div>` : '';
  let foot;
  if (wizard) foot = `<button class="cps" data-act="${i > 0 ? 'back' : 'reset'}">${i > 0 ? 'Назад' : 'Отмена'}</button>${S.step === 'review' ? `<button class="cps pr" data-act="save" ${off}>Создать</button>` : `<button class="cps pr" data-act="next" ${off}>Далее</button>`}`;
  else if (sub) foot = `<button class="cps pr" data-act="go" data-v="review" aria-label="Готово" ${off}>${ic('check', 20)}</button>`;
  else foot = `<button class="cps" data-act="reset">Отмена</button><button class="cps pr" data-act="save" ${(S.isNew || anyChange()) && !noConnect() ? '' : 'disabled'}>${S.isNew ? 'Создать' : 'Сохранить'}</button>`;
  return `<div><span class="cap">iPhone и Android</span><div class="phone"><div class="p-status"><span>9:41</span><i></i><span></span></div>
    <div class="p-h">${sub ? `<button class="p-ib" data-act="go" data-v="review" aria-label="Назад">${ic('chevron-left', 18)}</button>` : ''}<h2>${title}</h2><button class="p-ib" data-act="reset" aria-label="Закрыть">${ic('x', 17)}</button></div>
    <div class="p-sub">${wizard ? `Шаг ${i + 1} из ${f.length} · ${esc(S.u.name)}` : `${esc(S.u.name)} · ${esc(S.u.login)}`}</div>
    ${wizard ? `<div class="p-steps">${f.map((s, n) => `<i class="${n <= i ? (n < i && summary(s)[1] ? 'bad' : 'on') : ''}"></i>`).join('')}</div>` : ''}
    <div class="p-b">${PBODY[S.step]()}</div>${total}<div class="p-f">${foot}</div></div></div>`;
}

/* ---------- what the user sees ---------- */
function menuItems() {
  const u = S.u, m = effModules(), adm = u.role === 'admin';
  const has = (x) => adm || m.includes(x);
  const page = adm || u.a.devSection;
  return { files: has('files'), mgr: has('processes') || has('services') || has('users'), page };
}
function uTree(devs) {
  const ids = new Set(devs.map((d) => d.id));
  const out = [];
  const walk = (f, depth) => {
    const n = under(f).filter((d) => ids.has(d.id)).length;
    if (!n) return;
    const open = depth === 0 || S.open.has('u' + f.id) || f.id === 'buh';
    out.push(`<div class="uh" style="padding-left:${4 + depth * 14}px" data-act="uopen" data-v="${f.id}">${ic(open ? 'chevron-down' : 'chevron-right', 13)}${ic('folder', 13)}<span>${f.name}</span><em>${n}</em></div>`);
    if (!open) return;
    f.kids.forEach((k) => walk(k, depth + 1));
    f.devs.filter((d) => ids.has(d.id)).forEach((d) => out.push(`<div class="us" style="padding-left:${24 + depth * 14}px"><span class="dotg"></span><span>${d.name}</span></div>`));
  };
  TREE.forEach((f) => walk(f, 0));
  walk(LOOSE, 0);
  return out.join('') || '<p class="dim" style="padding:8px">Нет доступных устройств</p>';
}
function userView() {
  const u = S.u, adm = u.role === 'admin', aud = u.role === 'auditor';
  const devs = adm ? allDevices() : visible();
  const it = menuItems();
  const tabs = aud ? ['dash'] : adm ? ['console', 'dash', 'web'] : ['console', ...(u.a.devSection ? ['dash'] : [])];
  const T = { console: ['terminal', 'Консоль'], dash: ['computer', 'Устройства'], web: ['waypoints', 'Ресурсы'] };
  const row = (on, i, t, why) => (on ? `<div>${ic(i, 14)}<span>${t}</span></div>` : `<div class="gone">${ic(i, 14)}<span>${t}</span><em>${why}</em></div>`);
  const rail = ['star', ...(effModules().includes('terminal') || adm ? ['terminal'] : []), ...(effModules().includes('desktop') || adm ? ['monitor'] : []), ...(effModules().some((m) => m.startsWith('assistant')) || u.a.qs || adm ? ['life-buoy'] : []), ...(u.a.web.length || adm ? ['waypoints'] : [])];
  if (S.platform === 'desktop') {
    return `<div><span class="cap">Компьютер: что увидит ${esc(u.name)} (${ROLES[u.role][0].toLowerCase()})</span><div class="udesk">
      <div class="utop"><b>Linager</b>${tabs.map((t, i) => `<button class="${i === 0 ? 'on' : ''}">${ic(T[t][0], 14)}${T[t][1]}</button>`).join('')}</div>
      <div class="ubody">${aud ? `<div style="flex:1;padding:14px;display:flex;flex-wrap:wrap;gap:8px;align-content:flex-start;overflow:auto">${devs.map((d) => `<div class="box" style="width:170px;padding:10px 12px"><div style="display:flex;gap:7px;align-items:center"><span class="dotg"></span><b style="font-weight:500">${d.name}</b></div><div class="dim mono">${d.addr}</div></div>`).join('')}</div>`
        : `<div class="urail">${rail.map((r, i) => `<span class="${i === 1 ? 'on' : ''}">${ic(r, 16)}</span>`).join('')}</div><div class="uside">${uTree(devs)}</div>
        <div class="umain">${devs.length ? `<div class="ctx" style="left:12px;top:70px">${row(true, 'star', 'Избранное')}<hr>${row(it.files, 'folder', 'Файлы', 'нет модуля')}${row(it.mgr, 'activity', 'Диспетчер', 'нет модулей')}<hr>${row(it.page, 'arrow-up', 'Открыть страницу устройства', 'нет раздела')}</div>` : ''}</div>`}</div></div></div>`;
  }
  const secs = aud ? [['computer', 'Устройства']] : [['terminal', 'Консоль'], ...(adm || u.a.devSection ? [['computer', 'Устройства']] : [])];
  const modes = rail.map((r) => ({ star: 'Избранное', terminal: 'Терминал', monitor: 'RDP', 'life-buoy': 'Помощник', waypoints: 'Ресурсы' }[r])).map((t, i) => [rail[i], t]);
  const drawer = `<div class="drawer"><h3>Linager</h3>${aud ? ['Все', 'С проблемами', 'Не в сети'].map((t, i) => `<div class="mrow ${i === 0 ? 'on' : ''}">${ic('computer', 18)}${t}</div>`).join('') : modes.map(([i, t], n) => `<div class="mrow ${n === 1 ? 'on' : ''}">${ic(i, 18)}${t}</div>`).join('')}
    <span style="flex:1"></span><div class="secpick">${[...secs, ['settings', 'Настройки']].map(([i, t], n) => `<span class="${n === 0 ? 'on' : ''}">${ic(i, 19)}${t}</span>`).join('')}</div></div>`;
  const prows = `<div class="menu2">${row(it.page, 'computer', 'Страница устройства', 'нет раздела')}${row(true, 'copy', 'Скопировать адрес')}</div>`;
  return `<div><span class="cap">Телефон: меню</span><div class="uphone"><div class="p-status"><span>9:41</span><i></i><span></span></div>${drawer}</div></div>
    ${aud ? '' : `<div><span class="cap">Телефон: действия с выбранным устройством</span><div class="uphone"><div class="p-status"><span>9:41</span><i></i><span></span></div><div class="ulist">${uTree(devs)}</div>
      <div class="sel-panel"><div class="row2"><span class="cps pr">${ic('terminal', 17)}Терминал</span><span class="cps" style="flex:0 0 52px">${ic('star', 17)}</span></div>${prows}</div></div></div>`}`;
}

/* ---------- render and events ---------- */
const NOTES = {
  edit: 'Макет живой: шаги, папки, теги, переключатели и модули нажимаются. Один и тот же черновик показан на компьютере, телефоне и в виде «Что увидит пользователь».',
  user: 'Так выглядят приложения у пользователя с тем доступом, который собран в редакторе. Зачёркнутое пропадает: его не будет в меню.',
};
function render() {
  const keep = ['.pane-b', '.p-b', '.rail'].map((s) => [s, $(s)?.scrollTop || 0]);
  const focus = document.activeElement?.dataset?.in, pos = document.activeElement?.selectionStart;
  $('#note').textContent = NOTES[S.view];
  $('#stage').innerHTML = S.view === 'user' ? userView() : S.platform === 'desktop' ? desktop() : phone();
  document.querySelectorAll('input[data-mix="1"]').forEach((i) => { i.indeterminate = true; });
  keep.forEach(([s, y]) => { const el = $(s); if (el) el.scrollTop = y; });
  if (focus) { const el = $(`[data-in="${focus}"]`); if (el) { el.focus(); if (pos != null) el.setSelectionRange(pos, pos); } }
  document.querySelectorAll('.mk [data-mk]').forEach((b) => b.setAttribute('aria-pressed', String(S[b.dataset.mk] === b.dataset.v)));
}
function go(step) { S.step = step; S.seen.add(step); S.q = ''; const p = $('.pane-b, .p-b'); if (p) p.scrollTop = 0; }
const ACT = {
  go: (v) => go(v),
  next: () => go(flow()[flow().indexOf(S.step) + 1]),
  back: () => go(flow()[flow().indexOf(S.step) - 1]),
  reset: () => load(S.scenario),
  save: () => { S.was = clone(S.u); S.isNew = false; S.seen = new Set(flow()); go(S.u.role === 'admin' ? 'user' : 'review'); },
  role: (v) => { S.u.role = v; if (!flow().includes(S.step)) S.step = 'user'; },
  notify: () => { S.u.notify = !S.u.notify; },
  devsec: () => { S.u.a.devSection = !S.u.a.devSection; },
  devtab: (v) => { S.devTab = v; },
  open: (v) => { if (S.open.has(v)) S.open.delete(v); else S.open.add(v); },
  uopen: (v) => { const k = 'u' + v; if (S.open.has(k)) S.open.delete(k); else S.open.add(k); },
  expand: () => { S.open = new Set(allFolders().map((f) => f.id)); },
  collapse: () => { S.open = new Set(); },
  folder: (v) => { const f = folderState(folderById(v)); if (!f.inherited) toggleFolder(v); },
  dev: (v) => { const d = allDevices().find((x) => x.id === v); if (!byFolder(d) && !byTag(d)) toggle(S.u.a.devices, v); },
  tag: (v) => toggle(S.u.a.tags, v),
  mod: (v) => toggle(S.u.a.modules, v),
  grp: (v) => { const mods = v.split(','), a = S.u.a; const all = mods.every((m) => a.modules.includes(m)); a.modules = a.modules.filter((m) => !mods.includes(m)); if (!all) a.modules.push(...mods); },
  web: (v) => toggle(S.u.a.web, v),
  qs: () => { S.u.a.qs = !S.u.a.qs; },
  qstag: (v) => toggle(S.u.a.qsTags, v),
  total: () => { S.totalOpen = !S.totalOpen; },
};
document.addEventListener('click', (e) => {
  const mk = e.target.closest('[data-mk]');
  if (mk) {
    const { mk: key, v } = mk.dataset;
    if (key === 'theme') { document.documentElement.dataset.theme = v; S.theme = v; }
    else if (key === 'scenario') load(v);
    else S[key] = v;
    render();
    return;
  }
  const el = e.target.closest('[data-act]');
  if (!el || !ACT[el.dataset.act]) return;
  /* a label forwards its click to its checkbox: take the click of the checkbox only */
  if (el.tagName !== 'INPUT' && e.target.closest('label.mod')) return;
  e.preventDefault();
  ACT[el.dataset.act](el.dataset.v);
  setTimeout(render);
});
document.addEventListener('input', (e) => {
  const k = e.target.dataset.in;
  if (!k) return;
  if (k === 'q') S.q = e.target.value; else S.u[k] = e.target.value;
  render();
});

const params = new URLSearchParams(location.hash.slice(1));
S.theme = params.get('theme') || 'dark';
document.documentElement.dataset.theme = S.theme;
load(params.get('scenario') || 'new');
S.platform = params.get('platform') || 'desktop';
S.view = params.get('view') || 'edit';
if (params.get('step')) { S.step = params.get('step'); FLOW[S.u.role].forEach((s) => S.seen.add(s)); }
if (params.get('demo')) { Object.assign(S.u.a, { folders: ['buh', 'web'], devices: ['s1'], tags: ['backup'], modules: ['terminal', 'desktop', 'assistant', 'files'], web: ['c', 'g'], qs: true, qsTags: ['bh'], devSection: params.get('demo') !== 'console' }); S.open = new Set(['msk', 'buh', 'dc']); }
render();

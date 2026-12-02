// Mockup of the pages of management of the iOS application. The look, the rows with a swipe, the sheets and the panel are the ones of
// docs/design/ios/index.html (its styles are taken by build.py). Sample data, nothing talks to a server.
const ic = (n, s = 20) => `<svg class="ic" width="${s}" height="${s}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${I[n] || ''}</svg>`;

/* ---------- the pieces of the application ---------- */
const chip = (t, tone = '') => `<span class="chip ${tone}">${t}</span>`;
const dot = (tone = '') => `<span class="dot ${tone}"></span>`;
const li = ({ lead = '', n, s = '', s2 = '', r = '', col = false, mono = false }) => `<div class="li">${lead}<div class="lt"><div class="ln" ${mono ? 'style="font-family:var(--mono);font-size:14px"' : ''}>${n}</div>${s ? `<div class="ls">${s}</div>` : ''}${s2 ? `<div class="ls">${s2}</div>` : ''}</div>${r ? `<div class="lr ${col ? 'col' : ''}">${r}</div>` : ''}</div>`;
/* a record: a tap opens its sheet, a swipe to the left picks it */
const sw = (P, id, inner, sheet) => `<div class="sw${P.sel === id ? ' sel' : ''}" data-sw="${id}" data-sheet="${sheet ?? id}"><div class="sw-act">${ic('cog', 22)}</div><div class="sw-fg">${inner}</div></div>`;
const plain = (inner, sheet) => `<div class="pl" ${sheet ? `data-sheet="${sheet}"` : ''}>${inner}</div>`;
const st = (t, link = '', sheet = '') => `<div class="st up-st"><span>${t}</span>${link ? `<button class="up-link" ${sheet ? `data-sheet="${sheet}"` : ''}>${link}</button>` : ''}</div>`;
const pcs = (P, key, items, cur) => `<div class="uptabs pcs">${items.map(([v, t, n]) => `<button class="pc ${(P[key] || cur) === v ? 'on' : ''}" data-set="${key}:${v}">${t}${n !== undefined ? `<b>${n}</b>` : ''}</button>`).join('')}</div>`;
const seg3 = (items, cur, key = '') => `<div class="seg3" style="grid-template-columns:repeat(${items.length},1fr)">${items.map(([v, t]) => `<button class="${v === cur ? 'on' : ''}" ${key ? `data-set="${key}:${v}"` : ''}>${t}</button>`).join('')}</div>`;
const btn = (label, cls = 'sec', icon = '', sheet = '', extra = '') => `<button class="upb ${cls}" ${sheet ? `data-sheet="${sheet}"` : ''} ${extra}>${icon ? ic(icon, 20) : ''}${label}</button>`;
const btns = (...b) => `<div class="top2">${b.join('')}</div>`;
const kv = (k, v) => `<div class="kv"><span>${k}</span><span>${v}</span></div>`;
const tg = (on, label, data = '') => `<button class="tg ${on ? 'on' : ''}" role="switch" aria-checked="${on}" aria-label="${label}" ${data}><i></i></button>`;
const kvt = (k, on, data = '') => `<div class="kv t"><span>${k}</span>${tg(on, k, data)}</div>`;
const nv = (icon, t, sub, right = '', sheet = '') => `<button class="nvrow" data-sheet="${sheet}"><span class="nvi">${ic(icon, 20)}</span><span class="nvt"><b>${t}</b><small>${sub}</small></span><span class="nvr">${right}${ic('right', 18)}</span></button>`;
const arow = (icon, t, s = '', bad = false, sheet = '') => `<button class="arow${bad ? ' bad' : ''}" ${sheet ? `data-sheet="${sheet}"` : 'data-close="1"'}><span class="hi2">${ic(icon, 18)}</span><span class="lt">${t}${s ? `<small>${s}</small>` : ''}</span></button>`;
const fld = (label, v = '', o = {}) => `<label class="fl"><span>${label}</span>${o.area ? `<textarea class="fi" rows="3">${v}</textarea>` : `<input class="fi${o.mono ? ' mono' : ''}" value="${v}" type="${o.type || 'text'}" placeholder="${o.ph || ''}">`}</label>`;
const lbl = (t) => `<div class="fl" style="margin-bottom:6px"><span>${t}</span></div>`;
const pick = (on, t, small = '', mono = false) => `<button class="pick ${on ? 'on' : ''}" data-tick="1"><span class="ckb">${ic('check', 16)}</span><span class="pt">${t}${small ? `<small class="${mono ? 'mono' : ''}">${small}</small>` : ''}</span></button>`;
const note = (tone, text, icon = 'info') => `<div class="upn ${tone}">${ic(icon, 18)}<span>${text}</span></div>`;
const foot = (...b) => b.join('');
const close = (t = 'Закрыть') => btn(t, 'sec', '', '', 'data-close="1"');
const ok = (t, cls = 'pri', icon = '') => btn(t, cls, icon, '', 'data-close="1"');
const sheet = (title, body, f = '', sub = '') => ({ title, body, foot: f, sub });
const confirm = (title, text, yes, danger = true) => sheet(title, `<p class="shp">${text}</p>`, foot(close('Отмена'), ok(yes, danger ? 'pri dng' : 'pri')));
const av = (name, off = false, sq = false) => `<span class="av ${off ? 'off' : ''} ${sq ? 'sq' : ''}">${name.slice(0, 1).toUpperCase()}</span>`;
const hi = (icon) => `<span class="hi2">${ic(icon, 18)}</span>`;
const upc = (icon, title, sub, inner = '') => `<div class="upc"><div class="uph"><span class="upi">${ic(icon, 22)}</span><div class="upt"><b>${title}</b><span>${sub}</span></div></div>${inner}</div>`;
const empty = (t) => `<div class="empty">${t}</div>`;
const lead2 = (t) => `<div class="lead2">${t}</div>`;
const countdown = (what) => sheet('Подтвердите изменения', `<div class="big">24 <small>секунды до отката</small></div><p class="shp">${what} применены. Если не подтвердить, агент сам вернёт прежние настройки, даже если связь пропала.</p>`, foot(ok('Откатить', 'bad'), ok('Подтвердить')));
const dbar = (text, apply = 'apply') => `<div class="dbar"><span>${text}</span><button class="upb sec" data-sheet="revert">Сбросить</button><button class="upb pri" data-sheet="${apply}">Применить</button></div>`;
/* the panel of the actions of the picked record: icons only */
const panel = (list) => `<div class="apanel">${list.map(([icon, label, sheetKey, bad]) => `<button class="ab ${bad ? 'bad' : ''}" aria-label="${label}" title="${label}" data-sheet="${sheetKey || ''}">${ic(icon, 22)}</button>`).join('')}</div>`;

/* =========================================================================== Docker */
const CONT = [
  { id: 'web', p: 'shop', img: 'nginx:1.27', up: true, d: 'Up 3 дня · CPU 0.4% · 38 МБ', new: true, ports: '80→80, 443→443' },
  { id: 'api', p: 'shop', img: 'ghcr.io/acme/api:2.4', up: true, d: 'Up 3 дня · CPU 6.2% · 412 МБ', ports: '8000→8000' },
  { id: 'db', p: 'shop', img: 'postgres:17', up: true, d: 'Up 3 дня · CPU 1.1% · 260 МБ', ports: '5432' },
  { id: 'grafana', p: 'monitoring', img: 'grafana/grafana:11.3', up: true, d: 'Up 12 часов · CPU 0.9% · 188 МБ', new: true, ports: '3000→3000' },
  { id: 'prometheus', p: 'monitoring', img: 'prom/prometheus:v3', up: false, d: 'Exited (1) 2 часа назад', ports: '9090→9090' },
];
const IMGS = [['nginx:1.27', '192 МБ', true], ['postgres:17', '438 МБ', true], ['redis:7', '117 МБ', false], ['‹без тега› 77d0ce', '281 МБ', false]];
const cRow = (P, c) => sw(P, c.id, li({ lead: dot(c.up ? '' : 'off'), n: c.id, s: c.img, s2: c.d, r: c.new ? chip('новый образ', 'warn') : '' }), `c:${c.id}`);
const iRow = (P, i) => (i[2] ? plain(li({ lead: hi('layers'), n: i[0], s: 'используется', r: i[1], mono: true }), `i:${i[0]}`) : sw(P, i[0], li({ lead: hi('layers'), n: i[0], s: 'не используется', r: i[1], mono: true }), `i:${i[0]}`));
const dTabs = (P) => pcs(P, 'tab', [['cont', 'Контейнеры', CONT.length], ['img', 'Образы', IMGS.length]], 'cont');
const imagesBody = (P) => `${btns(btn('Скачать образ', 'sec', 'download', 'pull'), btn('Очистить', 'sec', 'trash', 'prune'))}${lead2('Не используется 398 МБ. Используемые образы удалить нельзя.')}<div style="height:8px"></div>${IMGS.map((i) => iRow(P, i)).join('')}`;
const contPanel = (P) => (IMGS.some((i) => i[0] === P.sel) ? panel([['trash', 'Удалить образ', 'delimg', true], ['copy', 'Копировать имя']]) : panel([['update', 'Обновить образ', `up:${P.sel}`], ['rotate', 'Перезапустить'], ['square', 'Остановить'], ['lines', 'Логи', 'logs'], ['trash', 'Удалить', `rm:${P.sel}`, true], ['more', 'Ещё']]));
const dockerPage = {
  title: 'Docker',
  states: { swipe: ['web', 'api', 'grafana'], sheet: ['c:web', 'c:web', 'c:grafana'], form: ['up:web', 'upall', 'up:grafana'], images: true },
  A: {
    note: '<b>Проекты списком.</b> Контейнеры сгруппированы по проектам compose, у проекта своя кнопка «Обновить». Сверху «Проверить» и «Обновить все». Образы на второй вкладке со свайпом на удаление.',
    body: (P) => `${dTabs(P)}${(P.tab || 'cont') === 'img' ? imagesBody(P) : `${btns(btn('Проверить', 'sec', 'update', 'check'), btn('Обновить (2)', 'pri', 'download', 'upall'))}${['shop', 'monitoring'].map((p) => `${st(p, 'Обновить проект', `proj:${p}`)}${CONT.filter((c) => c.p === p).map((c) => cRow(P, c)).join('')}`).join('')}`}`,
  },
  B: {
    note: '<b>Сначала обновления.</b> Карточка сверху говорит, что можно обновить, и обновляет всё одной кнопкой. Ниже контейнеры и образы одним списком, без вкладок, как сейчас.',
    body: (P) => `${upc('download', 'Можно обновить: 2', 'проверено в 11:40', `<div class="upm"><div>${ic('box', 16)}web · nginx:1.27</div><div>${ic('box', 16)}grafana · grafana:11.3</div></div><div class="upa">${btn('', 'gho', 'update', 'check', 'aria-label="Проверить"')}${btn('Обновить все', 'pri', '', 'upall')}</div>`)}${st('Контейнеры')}${CONT.map((c) => cRow(P, c)).join('')}${st('Образы', 'Удалить неиспользуемые', 'prune')}${IMGS.map((i) => iRow(P, i)).join('')}${btns(btn('Скачать образ', 'sec', 'download', 'pull'))}`,
  },
  C: {
    note: '<b>Карточки проектов.</b> Каждый проект это карточка с состоянием и своими действиями, внутри его контейнеры. Границы проектов видны лучше всего, но список длиннее.',
    body: (P) => `${dTabs(P)}${(P.tab || 'cont') === 'img' ? imagesBody(P) : ['shop', 'monitoring'].map((p) => { const list = CONT.filter((c) => c.p === p); const up = list.filter((c) => c.up).length; return `<div class="upc" style="padding:14px 0 8px"><div class="uph" style="padding:0 16px"><span class="upi">${ic('layers', 22)}</span><div class="upt"><b>${p}</b><span>${up} из ${list.length} · есть новый образ</span></div></div><div class="upa" style="padding:0 16px;margin-bottom:8px">${btn('Логи', 'sec s', 'lines', 'logs')}${btn('Рестарт', 'sec s', 'rotate')}${btn('Обновить', 'pri s', 'download', `proj:${p}`)}</div>${list.map((c) => cRow(P, c)).join('')}</div>`; }).join('')}`,
  },
  panel: contPanel,
  sheet: (P, k) => {
    const [a, id] = k.split(':');
    const c = CONT.find((x) => x.id === id);
    if (a === 'c') return sheet(c.id, `${kv('Состояние', c.up ? chip('работает', 'ok') : chip('остановлен'))}${kv('Образ', `<span style="font-family:var(--mono)">${c.img}</span>`)}${kv('Порты', c.ports)}${kv('Проект', c.p)}${c.new ? note('warn', 'В реестре есть новый образ.', 'download') : ''}<div style="margin-top:8px">${arow('update', 'Обновить образ', 'Скачать и пересоздать через compose', false, `up:${c.id}`)}${arow('rotate', 'Перезапустить')}${arow(c.up ? 'square' : 'play', c.up ? 'Остановить' : 'Запустить')}${arow('lines', 'Логи', '', false, 'logs')}${arow('trash', 'Удалить контейнер', 'Данные томов останутся', true, `rm:${c.id}`)}</div>`, close(), c.d);
    if (a === 'up') return confirm(`Обновить ${id}?`, 'Скачается новый образ, контейнер будет пересоздан через compose. Он недоступен несколько секунд.', 'Обновить', false);
    if (a === 'upall') return confirm('Обновить 2 контейнера?', 'web и grafana: скачать новые образы и пересоздать.', 'Обновить все', false);
    if (a === 'proj') return confirm(`Обновить проект ${id}?`, 'docker compose pull и up -d для всех сервисов проекта.', 'Обновить', false);
    if (a === 'rm') return confirm(`Удалить ${id}?`, 'Контейнер будет остановлен и удалён. Действие необратимо.', 'Удалить');
    if (a === 'i') return sheet(id, `${kv('Размер', '117 МБ')}${kv('Используется', IMGS.find((x) => x[0] === id)?.[2] ? 'да' : 'нет')}${IMGS.find((x) => x[0] === id)?.[2] ? note('info', 'Образ использует контейнер: сначала удалите его.') : `<div style="margin-top:8px">${arow('trash', 'Удалить образ', 'Освободится место', true, 'delimg')}</div>`}`, close());
    if (a === 'delimg') return confirm('Удалить образ?', 'redis:7 · 117 МБ. Действие необратимо.', 'Удалить');
    if (a === 'prune') return confirm('Удалить неиспользуемые образы?', '2 образа, 398 МБ. Их не использует ни один контейнер.', 'Удалить');
    if (a === 'pull') return sheet('Скачать образ', fld('Образ и тег', '', { mono: 1, ph: 'nginx:1.27' }), foot(close('Отмена'), ok('Скачать')));
    if (a === 'check') return sheet('Проверка образов', note('ok', 'Проверено 5 контейнеров, новые образы есть у двух.', 'check'), close());
    if (a === 'logs') return sheet('Логи: web', '<div class="log" style="background:var(--term);border-radius:14px;padding:10px 12px">11:58:01 GET / 200 3ms\n11:58:11 GET /health 200 1ms\n11:58:14 POST /orders 201 48ms</div>', close());
  },
};

/* =========================================================================== Server users */
const HOSTS = {
  linux: [['ivan', 'Иван Петров', 'sudo', 2], ['deploy', 'Выкладка', 'sudo без пароля', 0], ['backup', 'Резервные копии', '', 0, 'заблокирован'], ['root', 'системная учётная запись', 'root', 0, '', true], ['www-data', 'системная', '', 0, '', true]],
  win: [['ivan', 'Иван Петров', 'Администратор', 1], ['test', 'Тестовый Вася', '', 0, 'отключён'], ['svc-backup', 'Резервные копии', '', 0], ['Гость', 'встроенная', '', 0, 'отключён', true]],
};
const hosts = (P) => HOSTS[P.os];
const uRow = (P, u) => sw(P, u[0], li({ lead: av(u[0], !!u[4] || u[5]), n: u[0], s: u[4] ? `<span class="warn">${u[4]}</span> · ${u[1]}` : u[1], r: `${u[2] ? chip(u[2], 'warn') : chip('обычный')}${u[3] ? `<span class="ls">${u[3] > 1 ? `сеансов: ${u[3]}` : 'в системе'}</span>` : ''}`, col: true }), `u:${u[0]}`);
const sessRow = (P) => `<div class="upc" style="margin-top:6px;padding:12px 14px"><div class="uph">${dot()}<div class="upt"><b>ivan</b><span>${P.os === 'win' ? 'консоль · активен' : 'SSH · 192.168.1.20 · 09:48'}</span></div>${btn('Завершить', 'bad s', '', 'end')}</div></div>`;
const usersPage = {
  title: 'Пользователи', os: true,
  states: { swipe: ['deploy', 'deploy', 'deploy'], sheet: ['u:ivan', 'u:ivan', 'u:ivan'], form: ['add', 'edit:ivan', 'add'] },
  A: {
    note: '<b>Как на компьютере.</b> Кто сейчас в системе сверху, затем «Добавить пользователя», фильтры и список. Нажатие открывает окно с действиями, свайп даёт панель из значков.',
    body: (P) => { const f = P.f || 'main'; const list = hosts(P).filter((u) => (f === 'main' ? !u[5] : f === 'adm' ? u[2] : u[5])); return `${sessRow(P)}${btns(btn('Добавить пользователя', 'pri', 'userplus', 'add'))}${pcs(P, 'f', [['main', 'Пользователи'], ['adm', 'Админы'], ['sys', 'Системные']], 'main')}<div style="height:8px"></div>${list.map((u) => uRow(P, u)).join('')}`; },
  },
  B: {
    note: '<b>Три вкладки.</b> «Люди», «Системные» и «Сеансы» переключаются сверху. Экран спокойнее, сеансы видны только на своей вкладке.',
    body: (P) => { const t = P.t || 'people'; return `<div style="padding:8px 16px 0">${seg3([['people', 'Люди'], ['sys', 'Системные'], ['sess', 'Сеансы']], t, 't')}</div>${t === 'sess' ? `<div style="height:8px"></div>${sw(P, 's1', li({ lead: dot(), n: 'ivan', s: P.os === 'win' ? 'консоль · активен' : 'SSH · 192.168.1.20 · с 09:48' }), 'end')}` : `${btns(btn('Добавить пользователя', 'pri', 'userplus', 'add'))}<div style="height:8px"></div>${hosts(P).filter((u) => (t === 'sys' ? u[5] : !u[5])).map((u) => uRow(P, u)).join('')}`}`; },
  },
  C: {
    note: '<b>Группы.</b> Администраторы, обычные и отключённые под своими заголовками, как службы по состоянию. «Добавить» это ссылка в заголовке первой группы.',
    body: (P) => { const a = hosts(P).filter((u) => !u[5]); return `${st('Администраторы', 'Добавить', 'add')}${a.filter((u) => u[2] && !u[4]).map((u) => uRow(P, u)).join('')}${st('Обычные')}${a.filter((u) => !u[2] && !u[4]).map((u) => uRow(P, u)).join('') || empty('Нет')}${st('Отключённые')}${a.filter((u) => u[4]).map((u) => uRow(P, u)).join('')}${btns(btn('Показать системные', 'sec', 'eye'))}`; },
  },
  panel: () => panel([['pencil', 'Изменить', 'edit:deploy'], ['key', 'Пароль', 'pw'], ['lock', 'Заблокировать', 'lockq'], ['trash', 'Удалить', 'del', true]]),
  sheet: (P, k) => {
    const [a, id] = k.split(':');
    const win = P.os === 'win';
    const u = hosts(P).find((x) => x[0] === id) || hosts(P)[0];
    const groups = win ? [['Администраторы', true], ['Пользователи', true], ['Пользователи удалённого рабочего стола', false]] : [['sudo', true], ['docker', true], ['www-data', false], ['adm', false]];
    if (a === 'u') return sheet(u[0], `${kv('Права', u[2] ? chip(u[2], 'warn') : 'обычный')}${kv('Группы', groups.filter((g) => g[1]).map((g) => g[0]).join(', '))}${kv('Последний вход', '02.12, 09:48')}${win ? '' : `${kv('UID', '1000')}${kv('Оболочка', '/bin/bash')}`}<div style="margin-top:8px">${arow('pencil', 'Изменить', 'Права и группы', false, `edit:${u[0]}`)}${arow('key', 'Сменить пароль', '', false, 'pw')}${win ? '' : arow('terminal', 'Терминал от имени пользователя')}${arow('lock', win ? 'Отключить' : 'Заблокировать', 'Войти будет нельзя', false, 'lockq')}${arow('trash', 'Удалить', '', true, 'del')}</div>`, close(), u[1]);
    if (a === 'add') return sheet('Новый пользователь', `${fld('Имя входа', '', { mono: 1 })}${fld(win ? 'Полное имя' : 'Описание')}${fld('Пароль', '', { type: 'password' })}${kvt('Права администратора', false, 'data-toggle="1"')}${lbl('Группы')}${groups.slice(1).map((g) => pick(false, g[0])).join('')}`, foot(close('Отмена'), ok('Создать')));
    if (a === 'edit') return sheet(`Изменить ${u[0]}`, `${win ? kvt('Права администратора', !!u[2], 'data-toggle="1"') : `${lbl('Права sudo')}${seg3([['no', 'Нет'], ['pw', 'С паролем'], ['nopw', 'Без пароля']], 'pw')}`}<div style="height:10px"></div>${lbl('Группы')}${groups.map((g) => pick(g[1], g[0])).join('')}`, foot(close('Отмена'), ok('Сохранить')));
    if (a === 'pw') return sheet('Новый пароль', `${fld('Пароль', '', { type: 'password' })}${fld('Ещё раз', '', { type: 'password' })}`, foot(close('Отмена'), ok('Сменить')));
    if (a === 'lockq') return confirm(win ? 'Отключить пользователя?' : 'Заблокировать пользователя?', 'Войти ни по паролю, ни по ключу будет нельзя. Сеансы завершатся.', win ? 'Отключить' : 'Заблокировать');
    if (a === 'del') return sheet('Удалить deploy?', `<p class="shp">Учётная запись исчезнет с сервера. Действие необратимо.</p>${win ? '' : kvt('Удалить домашний каталог', false, 'data-toggle="1"')}${fld('Для подтверждения введите имя', '', { mono: 1, ph: 'deploy' })}`, foot(close('Отмена'), ok('Удалить', 'pri dng')));
    if (a === 'end') return confirm('Завершить сеанс?', 'Процессы сеанса остановятся вместе с ним.', 'Завершить');
  },
};

/* =========================================================================== Firewall */
const RULES = [
  { id: 'r1', c: 'input', a: 'ok', what: 'TCP 22', src: '192.168.1.0/24', n: 'SSH из дома' },
  { id: 'r2', c: 'input', a: 'ok', what: 'TCP 80, 443', src: 'любой', n: 'веб' },
  { id: 'r3', c: 'input', a: 'ok', what: 'TCP 5432', src: '@db-clients', n: 'PostgreSQL' },
  { id: 'r4', c: 'input', a: 'bad', what: 'любой', src: '@blocked', n: 'заблокированные' },
  { id: 'r5', c: 'forward', a: 'ok', what: 'любой', src: 'docker0', n: 'контейнеры наружу' },
  { id: 'r6', c: 'output', a: 'rej', what: 'TCP 25', src: 'любой', n: 'почта напрямую' },
];
const POLICY = { input: 'drop', forward: 'drop', output: 'accept' };
/* what a rule does: a round mark, green lets through, red drops, amber refuses with an answer */
const ACTION = { ok: ['check', 'Разрешить'], bad: ['x', 'Отбросить'], rej: ['minus', 'Отклонить'] };
const rMark = (a) => `<span class="rmark ${a}" role="img" aria-label="${ACTION[a][1]}">${ic(ACTION[a][0], 17)}</span>`;
const rRow = (P, r) => sw(P, r.id, li({ lead: rMark(r.a), n: r.what, s: `${r.src}${r.n ? ` · ${r.n}` : ''}` }), `rule:${r.id}`);
const PORTS = [['6379', 'redis-server', 'bad', 'без правила, опасно'], ['8080', 'docker-proxy', 'warn', 'без правила'], ['22', 'sshd', 'ok', 'ограничен'], ['443', 'nginx', 'ok', 'открыт правилом']];
const portRows = () => PORTS.map((p) => plain(li({ n: `${p[0]}/tcp`, s: p[1], r: chip(p[3], p[2]), mono: true }), `port:${p[0]}`)).join('');
const listRows = (P) => [['@db-clients', '3 адреса'], ['@blocked', '4 адреса']].map((l) => sw(P, l[0], li({ lead: hi('lines'), n: l[0], s: l[1], mono: true }), `list:${l[0]}`)).join('');
const fwDbar = (P) => (P.draft ? dbar('2 изменения не применены') : '');
const firewallPage = {
  title: 'Файрвол', draft: true,
  states: { swipe: ['r2', 'r2', 'r2'], sheet: ['rule:r1', 'rule:r1', 'rule:r1'], form: ['new', 'new', 'port:6379'] },
  A: {
    note: '<b>Цепочки и разделы.</b> Все три цепочки списком, у каждой «+ Правило» и политика в заголовке. Ниже порты, списки, журнал и nftables отдельными строками. Черновик это полоса «Применить», как в «Доступе к серверу».',
    body: (P) => `${['input', 'forward', 'output'].map((c) => `${st(`${c} · ${POLICY[c]}`, '+ Правило', 'new')}${RULES.filter((r) => r.c === c).map((r) => rRow(P, r)).join('')}`).join('')}${st('Ещё')}${nv('plug', 'Открытые порты', '2 без правила', chip('2', 'bad'), 'ports')}${nv('lines', 'Списки адресов', '@db-clients, @blocked', '', 'lists')}${nv('info', 'Журнал', '37 запретов за час', '', 'journal')}${nv('code', 'nftables', 'весь набор правил', '', 'nft')}<div style="height:70px"></div>`,
  },
  B: {
    note: '<b>Одна цепочка за раз.</b> Переключатель input / forward / output сверху, под ним политика и «Добавить правило». Самый простой список, остальное за кнопками внизу.',
    body: (P) => { const c = P.c || 'input'; return `<div style="padding:8px 16px 0">${seg3([['input', 'input'], ['forward', 'forward'], ['output', 'output']], c, 'c')}</div>${kvt('Запрещать всё, что не разрешено', POLICY[c] === 'drop', 'data-sheet="policy"')}${btns(btn('Добавить правило', 'pri', 'plus', 'new'))}<div style="height:8px"></div>${RULES.filter((r) => r.c === c).map((r) => rRow(P, r)).join('')}${btns(btn('Порты', 'sec', 'plug', 'ports'), btn('Списки', 'sec', 'lines', 'lists'))}${btns(btn('Журнал', 'sec', 'info', 'journal'), btn('nftables', 'sec', 'code', 'nft'))}<div style="height:70px"></div>`; },
  },
  C: {
    note: '<b>Сначала порты.</b> Раздел начинается с того, что открыто наружу: нажатие на порт предлагает закрыть или ограничить. Правила и списки на соседних вкладках.',
    body: (P) => { const t = P.t || 'ports'; return `${upc('shieldok', 'Входящие запрещены', 'кроме разрешённых правилами', `<div class="upm"><div>${ic('alert', 16)}2 порта слушают без правила</div></div>`)}${pcs(P, 't', [['ports', 'Порты'], ['rules', 'Правила', RULES.length], ['lists', 'Списки', 2]], 'ports')}<div style="height:8px"></div>${t === 'ports' ? portRows() : t === 'rules' ? `${btns(btn('Добавить правило', 'pri', 'plus', 'new'))}${['input', 'forward', 'output'].map((c) => `${st(`${c} · ${POLICY[c]}`)}${RULES.filter((r) => r.c === c).map((r) => rRow(P, r)).join('')}`).join('')}` : `${btns(btn('Новый список', 'sec', 'plus', 'list:new'))}<div style="height:8px"></div>${listRows(P)}`}<div style="height:70px"></div>`; },
  },
  bar: fwDbar,
  panel: (P) => (String(P.sel).startsWith('@') ? panel([['pencil', 'Изменить', 'list:@blocked'], ['copy', 'Копировать'], ['trash', 'Удалить', 'del', true]]) : panel([['pencil', 'Изменить', 'rule:r2'], ['up', 'Выше'], ['down', 'Ниже'], ['copy', 'Копировать'], ['trash', 'Удалить', 'del', true]])),
  sheet: (P, k) => {
    const [a, id] = k.split(':');
    if (a === 'rule' || a === 'new') {
      const r = RULES.find((x) => x.id === id);
      return sheet(r ? 'Правило' : 'Новое правило', `${seg3([['ok', 'Разрешить'], ['bad', 'Отбросить'], ['rej', 'Отклонить']], r?.a || 'ok')}<div style="height:10px"></div>${lbl('Протокол')}${seg3([['tcp', 'TCP'], ['udp', 'UDP'], ['icmp', 'ICMP'], ['any', 'Любой']], r?.what.startsWith('TCP') || !r ? 'tcp' : 'any')}<div style="height:12px"></div>${fld('Порт: 22 или 80,443', r ? r.what.replace(/^TCP |^любой$/, '') : '', { mono: 1 })}${fld('Откуда: адрес, сеть или @список', r && r.src !== 'любой' ? r.src : '', { mono: 1 })}${fld('Комментарий', r?.n || '')}${kvt('Писать в журнал', false, 'data-toggle="1"')}`, foot(r ? ok('', 'gho', 'trash') : close('Отмена'), ok('В черновик')), r ? `цепочка ${r.c}` : 'цепочка input');
    }
    if (a === 'policy') return confirm('Изменить политику?', 'Всё, что не разрешено правилами, станет разрешено. Изменение уйдёт в черновик.', 'Изменить');
    if (a === 'ports') return sheet('Открытые порты', portRows(), close());
    if (a === 'port') return sheet(`Порт ${id}/tcp`, `${kv('Программа', PORTS.find((p) => p[0] === id)?.[1] || '')}${kv('Слушает', '0.0.0.0')}<div style="margin-top:8px">${arow('lock', 'Закрыть для всех', 'правило drop в input')}${arow('shield', 'Только с адресов', 'accept для них, drop для остальных', false, 'restrict')}</div>`, close());
    if (a === 'restrict') return sheet('Только с адресов', fld('Адрес, сеть или @список', '', { mono: 1, ph: '192.168.1.0/24' }), foot(close('Отмена'), ok('В черновик')));
    if (a === 'lists') return sheet('Списки адресов', `${['@db-clients', '@blocked'].map((l) => arow('lines', l, 'нажмите, чтобы изменить', false, `list:${l}`)).join('')}${arow('plus', 'Новый список', '', false, 'list:new')}`, close());
    if (a === 'list') return sheet(id === 'new' ? 'Новый список' : id, `${fld('Имя', id === 'new' ? '' : id.slice(1), { mono: 1 })}${fld('Адреса, по одному в строке', id === 'new' ? '' : '198.51.100.7\n203.0.113.99', { area: 1 })}`, foot(close('Отмена'), ok('В черновик')));
    if (a === 'journal') return sheet('Журнал', [['11:58', '203.0.113.99', '22'], ['11:57', '198.51.100.7', '3389']].map((e) => li({ lead: chip('отброшен', 'bad'), n: e[1], s: `${e[0]} · порт ${e[2]}`, mono: true })).join(''), close());
    if (a === 'nft') return sheet('nftables', '<div class="log" style="background:var(--term);border-radius:14px;padding:10px 12px">chain input {\n  policy drop;\n  tcp dport { 80, 443 } accept\n}</div>', close());
    if (a === 'del') return confirm('Удалить?', 'Запись уйдёт из черновика. Сервер изменится после «Применить».', 'Удалить');
    if (a === 'revert') return confirm('Сбросить черновик?', 'Неприменённые изменения пропадут.', 'Сбросить');
    if (a === 'apply') return sheet('Применить правила?', '<p class="shp">2 изменения: добавлено правило в input, изменён список @blocked.</p><p class="shp mute">Если не подтвердить за 30 секунд, агент вернёт прежние правила.</p>', foot(close('Отмена'), btn('Применить', 'pri', '', 'countdown')));
    if (a === 'countdown') return countdown('Правила файрвола');
  },
};

/* =========================================================================== Network */
const NIC = {
  linux: [{ id: 'ens18', d: 'физический · основной', up: true, ip: '192.168.1.40/24', gw: '192.168.1.1', mode: 'статический', mac: 'bc:24:11:7a:02:9e' }, { id: 'docker0', d: 'виртуальный', up: true, ip: '172.17.0.1/16', gw: '', mode: 'вручную', mac: '02:42:9f:11:60:aa', ro: true }, { id: 'ens19', d: 'физический', up: false, ip: '', gw: '', mode: 'DHCP', mac: 'bc:24:11:7a:02:9f' }],
  win: [{ id: 'Ethernet', d: 'Intel I219-LM', up: true, ip: '192.168.1.45/24', gw: '192.168.1.1', mode: 'статический', mac: '00:1A:2B:3C:4D:5E' }, { id: 'Wi-Fi', d: 'Intel Wi-Fi 6', up: false, ip: '', gw: '', mode: 'DHCP', mac: '00:1A:2B:3C:4D:5F' }],
};
const nics = (P) => NIC[P.os];
const nRow = (P, i) => sw(P, i.id, li({ lead: dot(i.up ? '' : 'off'), n: i.id, s: i.d, r: `<span style="font-family:var(--mono)">${i.ip || 'нет адреса'}</span><span class="ls">${i.mode}</span>`, col: true }), `nic:${i.id}`);
const netDbar = (P) => (P.draft && P.os === 'linux' ? dbar('Изменён ens18: не применено') : '');
const networkPage = {
  title: 'Сеть', os: true, draft: true,
  states: { swipe: ['ens19', 'ens18', 'ens19'], sheet: ['nic:ens18', 'nic:ens18', 'nic:ens18'], form: ['edit:ens18', 'edit:ens18', 'dns'] },
  A: {
    note: '<b>Паспорт подключения.</b> Как на компьютере: карточка основного интерфейса с адресом, шлюзом и DNS и кнопками «Изменить» и «DNS». Ниже остальные интерфейсы, маршруты и конфигурация.',
    body: (P) => { const m = nics(P)[0]; return `${upc('globe', `<i style="font-family:var(--mono);font-style:normal">${m.ip}</i>`, `${m.id} · ${m.d}`, `<div class="upm"><div>${ic('arrowr', 16)}шлюз ${m.gw} · ${m.mode}</div><div>${ic('globe', 16)}DNS ${m.gw}, 1.1.1.1</div><div>${ic('plug', 16)}${m.mac}</div></div><div class="upa">${btn('DNS', 'sec', '', 'dns')}${btn('Изменить', 'pri', 'pencil', `edit:${m.id}`)}</div>`)}${st('Другие интерфейсы')}${nics(P).slice(1).map((i) => nRow(P, i)).join('')}${P.os === 'linux' ? `${st('Ещё')}${nv('arrowr', 'Маршруты', 'по умолчанию через 192.168.1.1', '', 'routes')}${nv('code', 'Конфигурация', 'netplan · 50-cloud-init.yaml', '', 'config')}` : ''}<div style="height:70px"></div>`; },
  },
  B: {
    note: '<b>Список интерфейсов.</b> Все интерфейсы одинаковыми строками, DNS и маршруты ниже. Изменить можно свайпом или из окна интерфейса.',
    body: (P) => `${st('Интерфейсы')}${nics(P).map((i) => nRow(P, i)).join('')}${st('DNS', 'Изменить', 'dns')}${kv('Серверы', '192.168.1.1, 1.1.1.1')}${kv('Домены поиска', 'home.lan')}${P.os === 'linux' ? `${st('Маршруты')}${kv('default', '192.168.1.1 · ens18')}${kv('172.17.0.0/16', 'docker0')}${btns(btn('Конфигурация', 'sec', 'code', 'config'))}` : ''}<div style="height:70px"></div>`,
  },
  C: {
    note: '<b>Настройки строками.</b> Основной интерфейс как список параметров: нажатие на значение сразу открывает его правку. Быстрее всего поменять один адрес или DNS.',
    body: (P) => { const m = nics(P)[0]; const row = (k, v, s) => `<button class="nvrow" data-sheet="${s}"><span class="nvt"><b style="font-weight:400;color:var(--mute);font-size:12.5px">${k}</b><span style="font-family:var(--mono)">${v}</span></span><span class="nvr">${ic('right', 18)}</span></button>`; return `${st(`${m.id} · основной`)}${row('Режим', m.mode, `edit:${m.id}`)}${row('Адрес', m.ip, `edit:${m.id}`)}${row('Шлюз', m.gw, `edit:${m.id}`)}${row('DNS', '192.168.1.1, 1.1.1.1', 'dns')}${row('MTU', '1500', `edit:${m.id}`)}${kv('MAC', m.mac)}${st('Другие интерфейсы')}${nics(P).slice(1).map((i) => nRow(P, i)).join('')}${P.os === 'linux' ? btns(btn('Маршруты', 'sec', 'arrowr', 'routes'), btn('Конфигурация', 'sec', 'code', 'config')) : ''}<div style="height:70px"></div>`; },
  },
  bar: netDbar,
  panel: (P) => panel([['pencil', 'Изменить', `edit:${P.sel}`], ['power', 'Включить или выключить', 'toggle'], ['copy', 'Копировать адрес']]),
  sheet: (P, k) => {
    const [a, id] = k.split(':');
    const win = P.os === 'win';
    const i = nics(P).find((x) => x.id === id) || nics(P)[0];
    if (a === 'nic') return sheet(i.id, `${kv('Состояние', i.up ? chip('работает', 'ok') : chip('выключен'))}${kv('Режим', i.mode)}${kv('IPv4', i.ip || '—')}${kv('Шлюз', i.gw || '—')}${kv('MAC', i.mac)}${kv('MTU', '1500')}${win ? '' : kv('Приём / отдача', '18,4 / 6,1 ГБ')}${i.ro ? note('info', 'Этот интерфейс управляется системой, здесь его не меняют.') : ''}`, i.ro ? close() : foot(close(), btn('Изменить', 'pri', 'pencil', `edit:${i.id}`)), i.d);
    if (a === 'edit') return sheet(`Настройка ${i.id}`, `${i.id === nics(P)[0].id ? note('warn', 'Через этот интерфейс связан агент. Если связь пропадёт, настройки вернутся сами.', 'alert') : ''}<div style="height:10px"></div>${seg3(win ? [['static', 'Статический'], ['dhcp', 'DHCP']] : [['static', 'Статический'], ['dhcp', 'DHCP'], ['manual', 'Вручную']], i.mode === 'DHCP' ? 'dhcp' : 'static')}<div style="height:12px"></div>${fld('Адрес и маска', i.ip, { mono: 1 })}${fld('Шлюз', i.gw, { mono: 1 })}${win ? fld('DNS', '192.168.1.1, 1.1.1.1', { mono: 1 }) : `${fld('MTU', '1500', { mono: 1 })}${kvt('Интерфейс включён', i.up, 'data-toggle="1"')}`}`, foot(close('Отмена'), ok(win ? 'Применить' : 'В черновик')));
    if (a === 'dns') return sheet('DNS', `${fld('Серверы через запятую', '192.168.1.1, 1.1.1.1', { mono: 1 })}${fld('Домены поиска', 'home.lan', { mono: 1 })}`, foot(close('Отмена'), ok('Применить')));
    if (a === 'routes') return sheet('Маршруты', [['default', '192.168.1.1 · ens18'], ['172.17.0.0/16', 'docker0'], ['192.168.1.0/24', 'ens18']].map((r) => kv(r[0], r[1])).join(''), close());
    if (a === 'config') return sheet('Конфигурация', `<textarea class="fi" rows="9" style="height:auto;padding:10px 14px;font-family:var(--mono);font-size:12.5px">network:\n  version: 2\n  ethernets:\n    ens18:\n      addresses: [192.168.1.40/24]</textarea><p class="shp mute">Применяется с откатом через 30 секунд.</p>`, foot(close('Отмена'), btn('Применить', 'pri', '', 'countdown')));
    if (a === 'toggle') return confirm('Изменить состояние интерфейса?', 'Изменение уйдёт в черновик.', 'В черновик', false);
    if (a === 'revert') return confirm('Сбросить черновик?', 'Неприменённые изменения пропадут.', 'Сбросить');
    if (a === 'apply') return sheet('Применить настройки?', '<p class="shp">ens18: MTU 1500 → 9000.</p><p class="shp mute">Если не подтвердить за 30 секунд, агент вернёт прежние настройки.</p>', foot(close('Отмена'), btn('Применить', 'pri', '', 'countdown')));
    if (a === 'countdown') return countdown('Настройки сети');
  },
};

/* =========================================================================== Security */
const CHECKS = [['warn', 'Вход root по SSH', 'разрешён по ключу'], ['bad', 'Вход по паролю', 'разрешён'], ['ok', 'Вход по ключу', 'разрешён'], ['ok', 'Автообновления', 'включены']];
const checkRows = (list) => list.map((c) => li({ lead: `<span style="color:var(--${c[0] === 'ok' ? 'ok' : c[0] === 'bad' ? 'crit' : 'warn'}-t)">${ic(c[0] === 'ok' ? 'check' : 'alert', 20)}</span>`, n: c[1], r: c[2] })).join('');
const sessRows = (P) => [['ivan', '192.168.1.20 · с 09:48'], ['deploy', '192.168.1.31 · с 11:10']].map((s) => sw(P, s[0], li({ lead: dot(), n: s[0], s: `SSH · ${s[1]}` }), 'end')).join('');
const BANS = [['203.0.113.99', 'до 12:58 · 12 попыток'], ['198.51.100.7', 'до 13:20 · 8 попыток']];
const banRows = (P) => BANS.map((b) => sw(P, b[0], li({ lead: hi('lockc'), n: b[0], s: b[1], mono: true }), `ban:${b[0]}`)).join('');
const KEYS = [['ivan', 'ED25519 · ivan@macbook'], ['deploy', 'ED25519 · ci@build'], ['root', 'RSA 2048 · old-laptop', true]];
const keyRows = (P) => KEYS.map((k, i) => sw(P, `k${i}`, li({ lead: hi('key'), n: k[0], s: k[1], r: k[2] ? chip('слабый', 'bad') : '' }), `key:${i}`)).join('');
const loginRows = () => [['deploy', '11:10 · 192.168.1.31'], ['ivan', '09:48 · 192.168.1.20'], ['root', 'вчера · 198.51.100.9']].map((l) => plain(li({ n: l[0], s: l[1], r: l[0] === 'root' ? chip('перед этим 3 неудачи', 'warn') : '' }))).join('');
const tile = (icon, title, value, sub, s) => `<button class="tile" data-sheet="${s}"><span class="th">${ic(icon, 15)}${title}</span><b>${value}</b><small>${sub}</small></button>`;
const securityPage = {
  title: 'Безопасность',
  states: { swipe: ['ivan', 'ivan', '203.0.113.99'], sheet: ['checks', 'f2b', 'ban:203.0.113.99'], form: ['f2bset', 'banadd', 'banadd'] },
  A: {
    note: '<b>Плитки.</b> Как на компьютере: четыре плитки открывают окна (настройки, fail2ban, атаки, ключи). Под ними сеансы SSH со свайпом «завершить» и последние входы.',
    body: (P) => `<div class="tiles">${tile('shield', 'SSH', '<span style="color:var(--crit-t)">2</span>', 'замечания', 'checks')}${tile('shieldok', 'fail2ban', 'работает', 'заблокировано 2', 'f2b')}${tile('alert', 'Неудачи', '1 476', 'за 7 дней', 'attacks')}${tile('key', 'Ключи', '3', '<span style="color:var(--warn-t)">1 слабый</span>', 'keys')}</div>${st('Сейчас в системе')}${sessRows(P)}${st('Успешные входы')}${loginRows()}`,
  },
  B: {
    note: '<b>Строки разделов.</b> Привычные строки настроек: у каждой краткая сводка, нажатие открывает окно. Сеансы и замечания видны сразу.',
    body: (P) => `${st('Требует внимания')}${checkRows(CHECKS.slice(0, 2))}${st('Сейчас в системе')}${sessRows(P)}${st('Разделы')}${nv('shield', 'Настройки SSH и системы', '2 замечания', '', 'checks')}${nv('shieldok', 'fail2ban', 'работает · заблокировано 2', '', 'f2b')}${nv('alert', 'Неудачные входы', '1 476 за 7 дней', '', 'attacks')}${nv('key', 'Ключи доступа', '3, из них 1 слабый', '', 'keys')}${nv('lines', 'Успешные входы', 'последний: deploy, 11:10', '', 'logins')}`,
  },
  C: {
    note: '<b>Вкладки со списками.</b> «Обзор», «Блокировки», «Ключи», «Входы». Блокировки добавляются кнопкой и снимаются свайпом, ключи удаляются свайпом: больше всего прямых действий.',
    body: (P) => { const t = P.t || 'ban'; return `${pcs(P, 't', [['over', 'Обзор'], ['ban', 'Блокировки', 2], ['keys', 'Ключи', 3], ['in', 'Входы']], 'ban')}${t === 'over' ? `${checkRows(CHECKS)}${st('Сейчас в системе')}${sessRows(P)}` : t === 'ban' ? `${btns(btn('Заблокировать адрес', 'pri', 'plus', 'banadd'), btn('', 'gho', 'sliders', 'f2bset', 'aria-label="Настройки fail2ban"'))}${lead2('fail2ban: 5 попыток за 10 минут, бан на 1 час.')}<div style="height:8px"></div>${banRows(P)}` : t === 'keys' ? `${lead2('Открытые ключи, по которым можно войти.')}<div style="height:8px"></div>${keyRows(P)}` : `<div style="height:8px"></div>${loginRows()}`}`; },
  },
  panel: (P) => (String(P.sel).includes('.') ? panel([['check', 'Разблокировать', 'unban'], ['copy', 'Копировать адрес']]) : String(P.sel).startsWith('k') ? panel([['copy', 'Копировать отпечаток'], ['trash', 'Удалить ключ', 'delkey', true]]) : panel([['x', 'Завершить сеанс', 'end', true], ['copy', 'Копировать адрес']])),
  sheet: (P, k) => {
    const [a, id] = k.split(':');
    if (a === 'checks') return sheet('SSH и система', checkRows(CHECKS), close());
    if (a === 'f2b') return sheet('fail2ban', `${kv('Состояние', chip('работает', 'ok'))}${kv('Правило', '5 за 10 мин → 1 час')}${kv('Всего блокировок', '1 208')}<div style="margin-top:8px">${arow('plus', 'Заблокировать адрес', '', false, 'banadd')}${arow('lockc', 'Список блокировок', '2 адреса', false, 'bans')}${arow('sliders', 'Настройки', 'попытки, срок, исключения', false, 'f2bset')}</div>`, close());
    if (a === 'f2bset') return sheet('Настройки fail2ban', `${fld('Неудачных попыток', '5', { mono: 1 })}${fld('За сколько минут', '10', { mono: 1 })}${fld('Бан, минут', '60', { mono: 1 })}${fld('Не блокировать', '127.0.0.1/8 ::1 192.168.1.20', { mono: 1 })}`, foot(close('Отмена'), ok('Сохранить')));
    if (a === 'banadd') return sheet('Заблокировать адрес', `${fld('Адрес', '', { mono: 1, ph: '198.51.100.7' })}${lbl('Срок')}${seg3([['def', 'Обычный'], ['1h', '1 час'], ['1d', '24 часа'], ['7d', '7 дней']], 'def')}<p class="shp mute">Свой адрес приложение блокировать не даёт.</p>`, foot(close('Отмена'), ok('Заблокировать', 'pri dng')));
    if (a === 'bans') return sheet('Блокировки', BANS.map((b) => arow('lockc', b[0], b[1], false, `ban:${b[0]}`)).join(''), close());
    if (a === 'ban') return sheet(id, `${kv('Заблокирован', 'до 12:58')}${kv('Попыток', '12')}<div style="margin-top:8px">${arow('check', 'Разблокировать', '', false, 'unban')}</div>`, close());
    if (a === 'unban') return confirm('Разблокировать?', 'Адрес снова сможет подключаться.', 'Разблокировать', false);
    if (a === 'attacks') return sheet('Неудачные входы', `${kv('За 7 дней', '1 476')}${kv('Адресов', '212')}${st('Откуда')}${[['203.0.113.99', '612'], ['192.0.2.55', '204']].map((r) => li({ n: r[0], s: `${r[1]} попыток`, r: btn('Блок', 'bad s', '', 'banadd'), mono: true })).join('')}`, close());
    if (a === 'keys') return sheet('Ключи доступа', KEYS.map((x, i) => arow('key', x[0], x[1], false, `key:${i}`)).join(''), close());
    if (a === 'key') { const x = KEYS[+id]; return sheet(`Ключ ${x[0]}`, `${kv('Тип', x[1].split(' · ')[0])}${kv('Комментарий', x[1].split(' · ')[1])}${kv('Отпечаток', 'SHA256:q1vX…9fKe')}<div style="margin-top:8px">${arow('trash', 'Удалить ключ', 'Копия файла останется на сервере', true, 'delkey')}</div>`, close()); }
    if (a === 'delkey') return confirm('Удалить ключ?', 'Войти этим ключом будет нельзя.', 'Удалить');
    if (a === 'logins') return sheet('Успешные входы', loginRows(), close());
    if (a === 'end') return confirm('Завершить сеанс?', 'Процессы сеанса остановятся вместе с ним.', 'Завершить');
  },
};

/* =========================================================================== Management (Windows) */
const WSESS = [['i.petrova', 'консоль · активен', '', true], ['a.sidorov', 'RDP 10.0.2.15 · активен', '', true], ['m.kuznetsov', 'RDP 10.0.2.41 · отключён', 'off', false]];
const wRows = (P) => WSESS.map((s) => sw(P, s[0], li({ lead: dot(s[2]), n: s[0], s: s[1], r: s[3] ? `<span style="color:var(--accent-t)">${ic('buoy', 20)}</span>` : '' }), `s:${s[0]}`)).join('');
const rdpOn = (P) => P.rdp !== false;
const sasOn = (P) => P.sas === true;
const managePage = {
  title: 'Управление', windows: true,
  states: { swipe: ['i.petrova', 'i.petrova', 'i.petrova'], sheet: ['s:a.sidorov', 's:a.sidorov', 's:a.sidorov'], form: ['rdp', 'sas', 'rdp'] },
  A: {
    note: '<b>Две карточки и сеансы.</b> Как на компьютере: удалённый рабочий стол и Ctrl+Alt+Del карточками с переключателями, ниже сеансы Windows.',
    body: (P) => `${[['monitor', 'Удалённый рабочий стол', rdpOn(P), 'rdp', rdpOn(P) ? 'включён · порт 3389' : 'выключен'], ['kbd', 'Ctrl+Alt+Del', sasOn(P), 'sas', sasOn(P) ? 'разрешён Помощнику' : 'запрещён']].map(([icon, t, on, key, sub]) => `<div class="upc"><div class="uph"><span class="upi">${ic(icon, 22)}</span><div class="upt"><b>${t}</b><span>${sub}</span></div>${tg(on, t, `data-sheet="${key}"`)}</div></div>`).join('')}${st('Сеансы Windows')}${wRows(P)}`,
  },
  B: {
    note: '<b>Как настройки телефона.</b> Параметры строками с переключателями и пояснениями, затем сведения о службе и сеансы. Привычнее всего для iPhone.',
    body: (P) => `${st('Подключение')}${kvt('Удалённый рабочий стол (RDP)', rdpOn(P), 'data-sheet="rdp"')}${lead2('Нужен для RDP в Linager. Выключение запрещает новые подключения.')}${kvt('Ctrl+Alt+Del из Помощника', sasOn(P), 'data-sheet="sas"')}${lead2('Меняет политику Windows. Работает в сеансе консоли.')}${st('Служба RDP')}${kv('Порт', '3389')}${kv('Служба', rdpOn(P) ? 'работает' : 'остановлена')}${kv('Сеансов RDP', '2, активен 1')}${st('Сеансы Windows')}${wRows(P)}`,
  },
  C: {
    note: '<b>Сеансы главное.</b> Сначала кто в системе (чаще всего ради Помощника), параметры спрятаны в строки внизу.',
    body: (P) => `${st('Сейчас в Windows')}${wRows(P)}${st('Параметры')}${nv('monitor', 'Удалённый рабочий стол', rdpOn(P) ? 'включён · порт 3389' : 'выключен', chip(rdpOn(P) ? 'вкл.' : 'выкл.', rdpOn(P) ? 'ok' : ''), 'rdpinfo')}${nv('kbd', 'Ctrl+Alt+Del', 'из Помощника', chip(sasOn(P) ? 'разрешён' : 'запрещён', sasOn(P) ? 'ok' : 'warn'), 'sas')}`,
  },
  panel: () => panel([['buoy', 'Помощник'], ['x', 'Завершить сеанс', 'end', true], ['copy', 'Копировать имя']]),
  sheet: (P, k) => {
    const [a, id] = k.split(':');
    if (a === 's') { const s = WSESS.find((x) => x[0] === id); return sheet(s[0], `${kv('Сеанс', s[1])}<div style="margin-top:8px">${s[3] ? arow('buoy', 'Открыть в Помощнике', 'Видеть экран и управлять') : note('info', 'У отключённого сеанса нет экрана.')}${arow('x', 'Завершить сеанс', 'Несохранённые данные пропадут', true, 'end')}</div>`, close()); }
    if (a === 'rdp') return confirm(rdpOn(P) ? 'Выключить удалённый рабочий стол?' : 'Включить удалённый рабочий стол?', rdpOn(P) ? 'Windows перестанет принимать подключения по RDP. Открытые сеансы не прерываются.' : 'Windows начнёт принимать подключения по RDP.', rdpOn(P) ? 'Выключить' : 'Включить', rdpOn(P));
    if (a === 'rdpinfo') return sheet('Удалённый рабочий стол', `${kvt('Принимать подключения', rdpOn(P), 'data-sheet="rdp"')}${kv('Порт', '3389')}${kv('Служба', 'работает')}`, close());
    if (a === 'sas') return confirm(sasOn(P) ? 'Запретить Ctrl+Alt+Del?' : 'Разрешить Ctrl+Alt+Del?', 'Изменится политика Windows «Software SAS generation».', sasOn(P) ? 'Запретить' : 'Разрешить', sasOn(P));
    if (a === 'end') return confirm('Завершить сеанс?', 'Несохранённые данные пользователя пропадут.', 'Завершить');
  },
};

const PAGES = { docker: dockerPage, users: usersPage, firewall: firewallPage, network: networkPage, security: securityPage, manage: managePage };

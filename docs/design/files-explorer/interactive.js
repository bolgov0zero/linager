// The logic of the interactive boards (classic JS, no imports: it is pasted into the .dc.html by build.py and run by the node test as it is).
const INITIAL_TWO = /*TWO*/ true;
const T = (s) => { const m = s.match(/(\d+)\.(\d+)\.(\d+) (\d+):(\d+)/); return Date.UTC(+m[3], +m[2] - 1, +m[1], +m[4], +m[5]); };
const fmtSize = (b) => (b < 1024 ? b + ' Б' : b < 1048576 ? (b / 1024).toFixed(1).replace('.', ',') + ' КБ' : (b / 1048576).toFixed(1).replace('.', ',') + ' МБ');
const plural = (n, one, few, many) => (n % 10 === 1 && n % 100 !== 11 ? one : [2, 3, 4].includes(n % 10) && ![12, 13, 14].includes(n % 100) ? few : many);
const typeOf = (n) => {
  if (n.dir) return 'Папка с файлами';
  const dot = n.name.lastIndexOf('.');
  if (dot < 0 || dot === n.name.length - 1) return 'Файл';
  const ext = n.name.slice(dot + 1).toLowerCase();
  return ext === 'txt' ? 'Текстовый документ' : ['zip', 'gz'].includes(ext) ? 'Архив ' + ext.toUpperCase() : 'Файл ' + ext.toUpperCase();
};
const SPECIAL = { '.env': ['rw-------', 'www-data'], 'deploy.sh': ['rwxr-xr-x', 'deploy'], backups: ['rwxr-x---', 'root'], 'dump-2026-12-10.sql.gz': ['rw-r-----', 'root'], 'composer.json': ['rw-r--r--', 'deploy'], releases: ['rwxr-xr-x', 'deploy'], vendor: ['rwxr-xr-x', 'deploy'], storage: ['rwxrwxr-x', 'www-data'], 'error.log': ['rw-r-----', 'www-data'], 'nginx.conf': ['rw-r--r--', 'root'], 'README.md': ['rw-r--r--', 'deploy'] };
const rootOf = (nodes, id) => { let n = nodes[id]; while (n.parent) n = nodes[n.parent]; return n; };

function seed() {
  const nodes = {};
  let next = 1;
  const add = (parent, name, spec) => {
    const id = parent ? 'n' + next++ : name;
    nodes[id] = { id, parent, name, dir: !!spec.dir, kind: spec.dir ? 'dir' : spec.kind || 'file', size: spec.size || 0, date: spec.date || '12.12.2026 09:00' };
    nodes[id].ts = T(nodes[id].date);
    return id;
  };
  const tree = (parent, list) => {
    for (const [name, spec, kids] of list) {
      const id = add(parent, name, spec);
      if (kids) tree(id, kids);
    }
  };
  const d = (date) => ({ dir: true, date });
  const f = (size, date, kind) => ({ size, date, kind });
  nodes.pc = { id: 'pc', parent: null, name: 'Этот компьютер', dir: true, kind: 'pc', size: 0, date: '', ts: 0 };
  nodes['web-01'] = { id: 'web-01', parent: null, name: 'web-01', dir: true, kind: 'srv', size: 0, date: '', ts: 0 };
  nodes['db-01'] = { id: 'db-01', parent: null, name: 'db-01', dir: true, kind: 'srv', size: 0, date: '', ts: 0 };
  nodes['win-01'] = { id: 'win-01', parent: null, name: 'win-01', dir: true, kind: 'srv', size: 0, date: '', ts: 0 };
  tree('pc', [
    ['Рабочий стол', d('13.12.2026 09:03'), [['Ярлык на сайт.url', f(180, '01.12.2026 10:00')]]],
    ['Документы', d('14.12.2026 21:55'), [
      ['Отчёты', d('30.11.2026 17:00'), [['отчёт-ноябрь.pdf', f(1800000, '30.11.2026 17:00')]]],
      ['Проекты', d('14.12.2026 21:55'), [
        ['Заметки', d('13.12.2026 09:03'), [['идеи.txt', f(2100, '13.12.2026 09:03')], ['чеклист.md', f(900, '11.12.2026 12:30', 'code')]]],
        ['Сайт', d('14.12.2026 21:55'), [
          ['Бэкапы', d('10.12.2026 18:20'), [['site-2026-12-10.zip', f(15300000, '10.12.2026 18:20')]]],
          ['Конфиги', d('08.12.2026 10:02'), [['php.ini', f(74000, '08.12.2026 10:02', 'code')], ['app.env', f(1200, '08.12.2026 10:02')]]],
          ['deploy.sh', f(1900, '14.12.2026 21:50', 'code')], ['logo.svg', f(3800, '01.11.2026 12:00', 'code')], ['nginx.conf', f(3200, '09.12.2026 15:41', 'code')],
          ['notes.txt', f(812, '13.12.2026 09:03')], ['release-1.4.zip', f(23100000, '12.12.2026 09:00')],
        ]],
      ]],
    ]],
    ['Загрузки', d('12.12.2026 09:00'), [['installer.msi', f(48000000, '12.12.2026 08:59')]]],
    ['Диск C:', d('01.11.2026 08:00'), [['Program Files', d('01.11.2026 08:00'), []], ['Users', d('01.11.2026 08:00'), []]]],
  ]);
  tree('web-01', [
    ['etc', d('02.12.2026 11:20'), [['nginx', d('02.12.2026 11:20'), [['nginx.conf', f(3100, '02.12.2026 11:20', 'code')], ['mime.types', f(5300, '20.10.2026 09:00')]]], ['hosts', f(220, '20.10.2026 09:00')]]],
    ['var', d('14.12.2026 22:41'), [
      ['lib', d('08.12.2026 16:30'), []],
      ['log', d('14.12.2026 22:41'), [['syslog', f(8400000, '14.12.2026 22:41')], ['nginx', d('14.12.2026 22:41'), [['access.log', f(12000000, '14.12.2026 22:41')]]]]],
      ['www', d('12.12.2026 09:15'), [['site', d('12.12.2026 09:15'), [
        ['backups', d('10.12.2026 03:00'), [['dump-2026-12-10.sql.gz', f(50600000, '10.12.2026 03:00')]]],
        ['logs', d('14.12.2026 22:41'), [['error.log', f(320000, '14.12.2026 22:41')]]],
        ['public', d('12.12.2026 09:15'), [['robots.txt', f(64, '12.12.2026 09:15')]]],
        ['releases', d('12.12.2026 09:14'), []], ['storage', d('14.12.2026 18:02'), []], ['vendor', d('08.12.2026 16:30'), []],
        ['.env', f(1200, '08.12.2026 16:31')], ['composer.json', f(2400, '08.12.2026 16:30', 'code')], ['deploy.sh', f(1800, '12.12.2026 09:10', 'code')],
        ['error.log', f(320000, '14.12.2026 22:41')], ['index.php', f(1400, '12.12.2026 09:15', 'code')], ['nginx.conf', f(3100, '02.12.2026 11:20', 'code')],
        ['README.md', f(4600, '27.11.2026 14:05', 'code')],
      ]]]],
    ]],
    ['root', d('14.12.2026 20:00'), [['.bashrc', f(3500, '20.10.2026 09:00')], ['notes.txt', f(500, '14.12.2026 20:00')]]],
  ]);
  tree('db-01', [['etc', d('01.12.2026 10:00'), [['postgresql.conf', f(30000, '01.12.2026 10:00', 'code')]]], ['var', d('14.12.2026 23:00'), [['backups', d('14.12.2026 03:00'), [['db-2026-12-14.dump', f(220000000, '14.12.2026 03:00')]]]]]]);
  tree('win-01', [['inetpub', d('05.12.2026 12:00'), [['wwwroot', d('05.12.2026 12:00'), [['web.config', f(1500, '05.12.2026 12:00', 'code')]]]]], ['Users', d('01.11.2026 08:00'), []]]);
  const first = (parent, name) => Object.values(nodes).find((n) => n.parent === parent && n.name === name).id;
  const site = first(first(first('pc', 'Документы'), 'Проекты'), 'Сайт');
  const wsite = first(first(first('web-01', 'var'), 'www'), 'site');
  return { nodes, next, site, wsite };
}

class Component extends DCLogic {
  constructor(props) {
    super(props);
    const s = seed();
    this.next = s.next;
    this.state = {
      nodes: s.nodes, two: INITIAL_TWO, active: INITIAL_TWO ? 'left' : 'right', clip: null, xfer: null, toast: '', menu: null, view: 'details', confirm: null,
      open: { pc: true, 'web-01': true },
      left: { loc: s.site, sel: [], back: [], fwd: [], q: '', sortKey: 'name', sortDir: 1, rename: null },
      right: { loc: s.wsite, sel: [], back: [], fwd: [], q: '', sortKey: 'name', sortDir: 1, rename: null },
    };
    this.last = { left: {}, right: {} };
    for (const side of ['left', 'right']) this.last[side][rootOf(s.nodes, this.state[side].loc).id] = this.state[side].loc;
    this.expandTo(this.state.left.loc);
    this.expandTo(this.state.right.loc);
  }
  componentWillUnmount() { clearInterval(this.timer); clearTimeout(this.toastTimer); }

  // ---- the file system ------------------------------------------------------------------------------------------------------
  kids(id) { return Object.values(this.state.nodes).filter((n) => n.parent === id); }
  path(id) { const out = []; let n = this.state.nodes[id]; while (n) { out.unshift(n); n = n.parent ? this.state.nodes[n.parent] : null; } return out; }
  expandTo(id) { const open = this.state.open; for (const n of this.path(id)) open[n.id] = true; }
  unique(parent, name, except) {
    const used = new Set(this.kids(parent).filter((n) => n.id !== except).map((n) => n.name));
    if (!used.has(name)) return name;
    const dot = name.lastIndexOf('.');
    const [stem, ext] = dot > 0 ? [name.slice(0, dot), name.slice(dot)] : [name, ''];
    for (let i = 2; ; i++) if (!used.has(`${stem} (${i})${ext}`)) return `${stem} (${i})${ext}`;
  }
  clone(nodes, id, parent) {
    const src = nodes[id];
    const nid = 'n' + this.next++;
    nodes[nid] = { ...src, id: nid, parent, name: this.unique(parent, src.name) };
    for (const k of this.kids(id)) this.clone(nodes, k.id, nid);
    return nid;
  }
  remove(nodes, id) { for (const k of Object.values(nodes).filter((n) => n.parent === id)) this.remove(nodes, k.id); delete nodes[id]; }
  within(id, ancestor) { return this.path(id).some((n) => n.id === ancestor); }
  sizeOf(id) { return this.state.nodes[id].size + this.kids(id).reduce((a, k) => a + this.sizeOf(k.id), 0); }
  rightsOf(n) {
    const sp = SPECIAL[n.name];
    const root = rootOf(this.state.nodes, n.id).id;
    return { rights: sp ? sp[0] : n.dir ? 'rwxr-xr-x' : 'rw-r--r--', owner: sp ? sp[1] : root === 'web-01' ? 'www-data' : 'root' };
  }
  say(text) {
    clearTimeout(this.toastTimer);
    this.setState({ toast: text });
    this.toastTimer = setTimeout(() => this.setState({ toast: '' }), 2600);
  }

  // ---- the panes ------------------------------------------------------------------------------------------------------------
  go(side, id, how = 'new') {
    const p = this.state[side];
    const n = this.state.nodes[id];
    if (!n || !n.dir) return;
    if (how === 'new' && p.loc !== id) { p.back = [...p.back, p.loc]; p.fwd = []; }
    p.loc = id; p.sel = []; p.q = ''; p.rename = null;
    this.last[side][rootOf(this.state.nodes, id).id] = id;
    this.expandTo(id);
    this.setState({ [side]: p, active: side, open: this.state.open, menu: null });
  }
  goBack(side) { const p = this.state[side]; if (!p.back.length) return; const to = p.back[p.back.length - 1]; p.back = p.back.slice(0, -1); p.fwd = [...p.fwd, p.loc]; this.go(side, to, 'walk'); }
  goFwd(side) { const p = this.state[side]; if (!p.fwd.length) return; const to = p.fwd[p.fwd.length - 1]; p.fwd = p.fwd.slice(0, -1); p.back = [...p.back, p.loc]; this.go(side, to, 'walk'); }
  pickSource(side, root) { this.go(side, this.last[side][root] && this.state.nodes[this.last[side][root]] ? this.last[side][root] : root); }
  rowsOf(side) {
    const p = this.state[side];
    const q = p.q.trim().toLowerCase();
    const list = this.kids(p.loc).filter((n) => !q || n.name.toLowerCase().includes(q));
    const key = p.sortKey;
    const val = (n) => (key === 'size' ? n.size : key === 'date' ? n.ts : key === 'type' ? typeOf(n) : n.name);
    list.sort((a, b) => {
      if (a.dir !== b.dir) return a.dir ? -1 : 1;
      const x = val(a), y = val(b);
      return p.sortDir * (typeof x === 'number' ? x - y : String(x).localeCompare(String(y), 'ru'));
    });
    return list;
  }
  select(side, id, e) {
    const p = this.state[side];
    const multi = e && (e.ctrlKey || e.metaKey);
    p.sel = multi ? (p.sel.includes(id) ? p.sel.filter((x) => x !== id) : [...p.sel, id]) : [id];
    this.setState({ [side]: p, active: side, menu: null });
  }
  sortBy(side, key, dir) {
    const p = this.state[side];
    p.sortDir = dir || (p.sortKey === key ? -p.sortDir : 1);
    p.sortKey = key;
    this.setState({ [side]: p, active: side, menu: null });
  }
  other(side) { return side === 'left' ? 'right' : 'left'; }
  shown() { return this.state.two ? ['left', 'right'] : ['right']; }

  // ---- the commands ---------------------------------------------------------------------------------------------------------
  toggleMenu(name) { this.setState({ menu: this.state.menu === name ? null : name }); }
  cmdCreate(kind) {
    const side = this.state.active, p = this.state[side], nodes = this.state.nodes;
    if (p.loc === 'pc') return this.say('Откройте диск или папку, чтобы создать в ней новый элемент');
    const id = 'n' + this.next++;
    const dir = kind === 'dir';
    nodes[id] = { id, parent: p.loc, name: this.unique(p.loc, dir ? 'Новая папка' : 'Новый текстовый документ.txt'), dir, kind: dir ? 'dir' : 'file', size: 0, date: '15.12.2026 12:00', ts: T('15.12.2026 12:00') };
    p.sel = [id]; p.rename = { id, value: nodes[id].name };
    this.setState({ nodes, [side]: p, menu: null });
  }
  cmdClip(mode) {
    const side = this.state.active, p = this.state[side];
    if (p.sel.length === 0) return this.say('Сначала выберите файлы или папки');
    this.setState({ clip: { ids: [...p.sel], mode } });
    this.say((mode === 'cut' ? 'Вырезано: ' : 'Скопировано в буфер: ') + p.sel.length);
  }
  cmdPaste() {
    const c = this.state.clip, side = this.state.active, p = this.state[side], nodes = this.state.nodes;
    if (!c) return this.say('Буфер пуст');
    if (p.loc === 'pc') return this.say('Откройте диск или папку, чтобы вставить в неё');
    const made = [];
    for (const id of c.ids) {
      if (!nodes[id]) continue;
      if (c.mode === 'cut') {
        if (this.within(p.loc, id)) continue;
        nodes[id].parent = p.loc;
        nodes[id].name = this.unique(p.loc, nodes[id].name, id);
        made.push(id);
      } else made.push(this.clone(nodes, id, p.loc));
    }
    p.sel = made;
    this.setState({ nodes, [side]: p, clip: c.mode === 'cut' ? null : c });
    this.say('Вставлено: ' + made.length);
  }
  cmdRename() {
    const side = this.state.active, p = this.state[side];
    if (p.sel.length !== 1) return this.say('Выберите один элемент');
    p.rename = { id: p.sel[0], value: this.state.nodes[p.sel[0]].name };
    this.setState({ [side]: p });
  }
  commitRename(side) {
    const p = this.state[side], nodes = this.state.nodes;
    if (!p.rename) return;
    const v = (p.rename.value || '').trim();
    if (v && nodes[p.rename.id]) nodes[p.rename.id].name = this.unique(nodes[p.rename.id].parent, v, p.rename.id);
    p.rename = null;
    this.setState({ nodes, [side]: p });
  }
  cmdDelete() {
    const p = this.state[this.state.active];
    if (p.sel.length === 0) return this.say('Сначала выберите файлы или папки');
    this.setState({ confirm: { side: this.state.active, ids: [...p.sel] }, menu: null });
  }
  confirmDelete() {
    const c = this.state.confirm, p = this.state[c.side], nodes = this.state.nodes;
    for (const id of c.ids) if (nodes[id]) this.remove(nodes, id);
    p.sel = [];
    this.setState({ nodes, [c.side]: p, confirm: null });
    this.say('Удалено: ' + c.ids.length);
  }
  cmdTwo() { this.setState({ two: !this.state.two, active: this.state.two ? 'right' : 'left', menu: null }); }
  transfer(from, mode) {
    if (this.state.xfer) return this.say('Передача уже идёт');
    const p = this.state[from];
    if (p.sel.length === 0) return this.say('Выберите файлы в панели, откуда копировать');
    const to = this.other(from);
    if (this.state[to].loc === 'pc') return this.say('Откройте в другой панели диск или папку, чтобы передать туда');
    const bytes = p.sel.reduce((a, id) => a + this.sizeOf(id), 0);
    this.setState({ xfer: { from, to, mode, ids: [...p.sel], pct: 0, bytes }, active: from, menu: null });
    clearInterval(this.timer);
    this.timer = setInterval(() => this.tick(), 140);
  }
  tick() {
    const x = this.state.xfer;
    if (!x) return clearInterval(this.timer);
    x.pct = Math.min(100, x.pct + 11);
    if (x.pct < 100) return this.setState({ xfer: x });
    clearInterval(this.timer);
    const nodes = this.state.nodes, dest = this.state[x.to], src = this.state[x.from];
    for (const id of x.ids) if (nodes[id]) this.clone(nodes, id, dest.loc);
    if (x.mode === 'move') { for (const id of x.ids) if (nodes[id]) this.remove(nodes, id); src.sel = []; }
    this.setState({ nodes, xfer: null, [x.from]: src });
    this.say((x.mode === 'move' ? 'Перемещено: ' : 'Скопировано: ') + x.ids.length + ' → ' + this.path(dest.loc).map((n) => n.name).join(' › '));
  }
  cancelXfer() { clearInterval(this.timer); this.setState({ xfer: null }); this.say('Передача отменена'); }

  // ---- what the template shows ----------------------------------------------------------------------------------------------
  paneVm(side) {
    const p = this.state[side], nodes = this.state.nodes, two = this.state.two;
    const here = nodes[p.loc], root = rootOf(nodes, p.loc);
    const details = this.state.view === 'details';
    const wide = !two && details;
    const rows = this.rowsOf(side).map((n) => {
      const editing = !!p.rename && p.rename.id === n.id;
      const cut = this.state.clip && this.state.clip.mode === 'cut' && this.state.clip.ids.includes(n.id);
      const ro = this.rightsOf(n);
      return {
        id: n.id, name: n.name, dir: n.dir, code: !n.dir && n.kind === 'code', plain: !n.dir && n.kind !== 'code', editing, shown: !editing,
        date: n.date, size: n.dir ? '' : fmtSize(n.size), type: typeOf(n), rights: ro.rights, owner: ro.owner,
        cls: 'tr' + (p.sel.includes(n.id) ? ' sel' : '') + (cut ? ' cutx' : ''), value: editing ? p.rename.value : '',
        pick: (e) => this.select(side, n.id, e),
        open: () => (n.dir ? this.go(side, n.id) : this.select(side, n.id)),
        typing: (e) => { p.rename.value = e.target.value; this.setState({ [side]: p }); },
        keys: (e) => { if (e.key === 'Enter') this.commitRename(side); else if (e.key === 'Escape') { p.rename = null; this.setState({ [side]: p }); } },
        done: () => this.commitRename(side),
      };
    });
    // The address starts with the root (the computer or the server); what follows is the way. With two panels only the last two
    // parts stay, the earlier ones are under "…" (a menu), so that the address always has room.
    const rest = this.path(p.loc).slice(1);
    const keep = two ? 2 : 8;
    const hiddenParts = rest.slice(0, Math.max(0, rest.length - keep));
    const crumbs = rest.slice(hiddenParts.length).map((n) => ({ label: n.name, go: () => this.go(side, n.id) }));
    const hidden = hiddenParts.map((n) => ({ label: n.name, on: false, pick: () => this.go(side, n.id) }));
    const total = rows.length, sel = p.sel.filter((id) => nodes[id]);
    const selBytes = sel.reduce((a, id) => a + this.sizeOf(id), 0);
    const mark = (k) => ({ up: p.sortKey === k && p.sortDir === 1, down: p.sortKey === k && p.sortDir === -1 });
    // only the left panel changes its source (this computer or another server); the right one is always the server the window was opened for
    const sources = ['pc', 'db-01', 'win-01'].map((id) => ({ label: nodes[id].name, pc: id === 'pc', srv: id !== 'pc', on: root.id === id, pick: () => this.pickSource(side, id) }));
    return {
      id: side, cls: 'pane' + (this.state.active === side && two ? ' act' : ''), activate: () => this.state.active !== side && this.setState({ active: side }),
      rootLabel: root.name, rootPc: root.kind === 'pc', rootSrv: root.kind === 'srv', rootGo: () => this.go(side, root.id),
      canPick: two && side === 'left', crumbs, hidden, hasHidden: hidden.length > 0, hidOpen: this.state.menu === 'hid-' + side, hidToggle: () => this.toggleMenu('hid-' + side), rows, empty: rows.length === 0, midBefore: side === 'right' && two,
      wide, details, list: !details, two, single: !two,
      back: () => this.goBack(side), backCls: 'nb' + (p.back.length ? '' : ' dis'), fwd: () => this.goFwd(side), fwdCls: 'nb' + (p.fwd.length ? '' : ' dis'),
      up: () => here.parent && this.go(side, here.parent), upCls: 'nb' + (here.parent ? '' : ' dis'),
      refresh: () => this.say('Список обновлён'),
      sortName: () => this.sortBy(side, 'name'), sortDate: () => this.sortBy(side, 'date'), sortType: () => this.sortBy(side, 'type'), sortSize: () => this.sortBy(side, 'size'),
      nameUp: mark('name').up, nameDown: mark('name').down, dateUp: mark('date').up, dateDown: mark('date').down, typeUp: mark('type').up, typeDown: mark('type').down, sizeUp: mark('size').up, sizeDown: mark('size').down,
      status: total + ' ' + plural(total, 'элемент', 'элемента', 'элементов') + (sel.length ? ' · выбрано ' + sel.length + ', ' + fmtSize(selBytes) : ''),
      where: this.path(p.loc).map((n) => n.name).join(' › '),
      srcOpen: this.state.menu === 'src-' + side, srcToggle: () => this.toggleMenu('src-' + side), sources,
      q: p.q, setQ: (e) => { p.q = e.target.value; this.setState({ [side]: p, active: side }); },
      toRight: () => this.transfer('left', 'copy'), toLeft: () => this.transfer('right', 'copy'),
    };
  }
  treeVm() {
    const out = [];
    const { nodes, open } = this.state;
    const act = this.state[this.shown()[0]].loc;
    const walk = (id, depth) => {
      const n = nodes[id];
      const subdirs = this.kids(id).filter((k) => k.dir).sort((a, b) => a.name.localeCompare(b.name, 'ru'));
      const isOpen = !!open[id];
      out.push({
        label: n.name, pad: 6 + depth * 16, cls: 'ni' + (act === id ? ' on' : ''),
        caretOpen: subdirs.length > 0 && isOpen, caretClosed: subdirs.length > 0 && !isOpen,
        pc: n.kind === 'pc', srv: n.kind === 'srv', dir: n.kind === 'dir' && !isOpen, dirOpen: n.kind === 'dir' && isOpen,
        go: () => this.go(this.shown()[0], id),
        toggle: () => { open[id] = !open[id]; this.setState({ open }); },
      });
      if (isOpen) for (const k of subdirs) walk(k.id, depth + 1);
    };
    walk(rootOf(nodes, act).id, 0);
    return out;
  }
  renderVals() {
    const s = this.state;
    const panes = this.shown().map((side) => this.paneVm(side));
    const a = s[s.active];
    const x = s.xfer;
    const sorts = [['name', 'Имя'], ['date', 'Дата изменения'], ['type', 'Тип'], ['size', 'Размер']].map(([k, label]) => ({ label, on: a.sortKey === k, pick: () => this.sortBy(s.active, k, a.sortKey === k ? a.sortDir : 1) }));
    const orders = [[1, 'По возрастанию'], [-1, 'По убыванию']].map(([d, label]) => ({ label, on: a.sortDir === d, pick: () => this.sortBy(s.active, a.sortKey, d) }));
    const views = [['details', 'Подробно'], ['list', 'Список']].map(([k, label]) => ({ label, on: s.view === k, pick: () => this.setState({ view: k, menu: null }) }));
    const open = (n) => s.menu === n;
    return {
      panes, tree: s.two ? [] : this.treeVm(), two: s.two, single: !s.two, toast: s.toast, hasToast: !!s.toast,
      q: a.q, setQ: (e) => { a.q = e.target.value; this.setState({ [s.active]: a }); },
      create: () => this.toggleMenu('create'), newDir: () => this.cmdCreate('dir'), newFile: () => this.cmdCreate('file'),
      cut: () => this.cmdClip('cut'), copy: () => this.cmdClip('copy'), paste: () => this.cmdPaste(), rename: () => this.cmdRename(), del: () => this.cmdDelete(), toggleTwo: () => this.cmdTwo(),
      upload: () => this.say('В приложении откроется выбор файлов этого компьютера'), download: () => this.say('В приложении откроется выбор папки для сохранения'),
      sortToggle: () => this.toggleMenu('sort'), viewToggle: () => this.toggleMenu('view'), more: () => this.toggleMenu('more'),
      createOpen: open('create'), sortOpen: open('sort'), viewOpen: open('view'), moreOpen: open('more'), anyMenu: !!s.menu, closeMenus: () => this.setState({ menu: null }),
      sorts, orders, views, moreProps: () => this.say('Свойства откроются в отдельном окне'),
      twoCls: 'cb' + (s.two ? ' on' : ''), twoLabel: s.two ? 'Одна панель' : 'Две панели',
      copyOther: () => this.transfer(s.active, 'copy'), moveOther: () => this.transfer(s.active, 'move'),
      hasXfer: !!x, xferText: x ? (x.mode === 'move' ? 'Перемещение: ' : 'Копирование: ') + x.ids.length + ' ' + plural(x.ids.length, 'элемент', 'элемента', 'элементов') + ' → ' + this.path(s[x.to].loc).map((n) => n.name).join(' › ') : '',
      xferPct: x ? x.pct : 0, xferInfo: x ? x.pct + '% · ' + fmtSize(Math.round(x.bytes * x.pct / 100)) + ' из ' + fmtSize(x.bytes) : '', cancel: () => this.cancelXfer(),
      clipText: s.clip ? (s.clip.mode === 'cut' ? 'Вырезано: ' : 'В буфере: ') + s.clip.ids.length : '',
      hasConfirm: !!s.confirm, confirmText: s.confirm ? 'Удалить ' + s.confirm.ids.length + ' ' + plural(s.confirm.ids.length, 'элемент', 'элемента', 'элементов') + '? Это действие нельзя отменить.' : '',
      confirmYes: () => this.confirmDelete(), confirmNo: () => this.setState({ confirm: null }),
    };
  }
}

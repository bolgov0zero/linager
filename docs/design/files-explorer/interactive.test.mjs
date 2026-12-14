// Run with: node --test docs/design/files-explorer/interactive.test.mjs
// The logic of the clickable boards runs here as it is pasted into the .dc.html, with a stub of DCLogic.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

globalThis.DCLogic = class { constructor(p) { this.props = p || {}; } setState(o) { this.state = { ...this.state, ...o }; } };
const read = (two) => readFileSync(new URL('./interactive.js', import.meta.url), 'utf8').replace('/*TWO*/ true', two ? 'true' : 'false') + ';return Component;';
const fresh = (two = true) => new (new Function('DCLogic', read(two))(DCLogic))({});
const names = (c, side) => c.rowsOf(side).map((n) => n.name);
const done = (c) => { clearTimeout(c.toastTimer); clearInterval(c.timer); };

test('two panels start without a tree: this computer on the left, the server on the right', () => {
  const c = fresh(), v = c.renderVals();
  assert.equal(v.panes.length, 2);
  assert.deepEqual(v.tree, []);
  assert.equal(v.panes[0].rootLabel, 'Этот компьютер');
  assert.equal(v.panes[1].rootLabel, 'web-01');
  // the address keeps the last two parts, the earlier ones are folded under "…"
  assert.deepEqual(v.panes[0].crumbs.map((x) => x.label), ['Проекты', 'Сайт']);
  assert.deepEqual(v.panes[0].hidden.map((x) => x.label), ['Документы']);
  assert.deepEqual(v.panes[1].crumbs.map((x) => x.label), ['www', 'site']);
  assert.deepEqual(v.panes[1].hidden.map((x) => x.label), ['var']);
  assert.equal(v.panes[0].wide, false); // the narrow columns
  assert.equal(v.panes[0].rows[0].dir, true); // folders first
});

test('one panel starts with the tree of the server, wide columns, no favourites', () => {
  const c = fresh(false), v = c.renderVals();
  assert.equal(v.panes.length, 1);
  assert.equal(v.panes[0].wide, true);
  assert.equal(v.tree[0].label, 'web-01');
  assert.equal(v.tree[0].srv, true);
  assert.ok(!v.tree.some((n) => ['Избранное', 'Этот компьютер'].includes(n.label)));
  const row = v.panes[0].rows.find((r) => r.name === '.env');
  assert.equal(row.rights, 'rw-------');
  assert.equal(row.owner, 'www-data');
  assert.equal(row.type, 'Файл ENV');
  assert.equal(v.panes[0].rows.find((r) => r.name === 'error.log').type, 'Файл LOG');
  v.panes[0].rows.find((r) => r.name === 'backups').open();
  assert.equal(c.renderVals().panes[0].rows[0].type, 'Архив GZ');
});

test('the tree opens folders, folds, and follows the place', () => {
  const c = fresh(false);
  const t = (l) => c.renderVals().tree.find((n) => n.label === l);
  t('etc').go();
  assert.equal(c.renderVals().panes[0].crumbs.at(-1).label, 'etc');
  assert.equal(t('etc').cls, 'ni on');
  assert.equal(t('www').caretOpen, true);
  t('www').toggle();
  assert.equal(t('www').caretClosed, true);
  assert.equal(t('site'), undefined);
});

test('a click selects, Ctrl adds, a double click opens, Back, Forward and Up walk', () => {
  const c = fresh(), v = () => c.renderVals().panes[0];
  v().rows[2].pick({});
  assert.equal(c.state.left.sel.length, 1);
  v().rows[3].pick({ ctrlKey: true });
  assert.equal(c.state.left.sel.length, 2);
  v().rows[0].open();
  assert.deepEqual(v().crumbs.map((x) => x.label).slice(-2), ['Сайт', 'Бэкапы']);
  v().back();
  assert.equal(v().crumbs.at(-1).label, 'Сайт');
  v().fwd();
  assert.equal(v().crumbs.at(-1).label, 'Бэкапы');
  v().up();
  v().up();
  assert.equal(v().crumbs.at(-1).label, 'Проекты');
  assert.equal(v().fwdCls, 'nb dis'); // a new way clears what lies forward
});

test('only the left panel changes its source; the right one is always the server of the window', () => {
  const c = fresh(), v = () => c.renderVals();
  assert.equal(v().panes[0].canPick, true);
  assert.equal(v().panes[1].canPick, false);
  assert.deepEqual(v().panes[0].sources.map((m) => m.label), ['Этот компьютер', 'db-01', 'win-01']);
  v().panes[0].srcToggle();
  assert.equal(v().panes[0].srcOpen, true);
  assert.equal(v().anyMenu, true);
  v().panes[0].sources.find((m) => m.label === 'db-01').pick();
  assert.equal(v().panes[0].rootLabel, 'db-01');
  assert.equal(c.state.menu, null);
  v().panes[0].sources.find((m) => m.label === 'Этот компьютер').pick();
  assert.deepEqual(v().panes[0].crumbs.map((x) => x.label), ['Проекты', 'Сайт']); // back where it was
  assert.equal(v().panes[1].rootLabel, 'web-01');
});

test('the folded part of the address opens as a menu and its items go there', () => {
  const c = fresh(), v = () => c.renderVals();
  v().panes[1].hidToggle();
  assert.equal(v().panes[1].hidOpen, true);
  v().panes[1].hidden[0].pick(); // var
  assert.deepEqual(v().panes[1].crumbs.map((x) => x.label), ['var']);
  assert.equal(v().panes[1].hasHidden, false);
  v().panes[1].rootGo();
  assert.equal(v().panes[1].crumbs.length, 0);
  assert.equal(v().panes[1].upCls, 'nb dis');
});

test('sorting by a header or by the menu, the search filters the active panel only', () => {
  const c = fresh();
  const p0 = () => c.renderVals().panes[0];
  p0().sortSize();
  const asc = p0().rows.filter((r) => !r.dir).map((r) => r.name);
  p0().sortSize();
  assert.deepEqual(p0().rows.filter((r) => !r.dir).map((r) => r.name), asc.reverse());
  assert.equal(p0().rows[0].dir, true);
  const sorts = c.renderVals().sorts;
  assert.deepEqual(sorts.map((m) => m.label), ['Имя', 'Дата изменения', 'Тип', 'Размер']);
  sorts[0].pick();
  assert.equal(c.state.left.sortKey, 'name');
  c.renderVals().setQ({ target: { value: 'nginx' } });
  assert.deepEqual(p0().rows.map((r) => r.name), ['nginx.conf']);
  assert.equal(c.renderVals().panes[1].rows.length, 13);
});

test('menus open one at a time and close on a pick', () => {
  const c = fresh();
  c.renderVals().create();
  assert.equal(c.renderVals().createOpen, true);
  c.renderVals().sortToggle();
  assert.equal(c.renderVals().createOpen, false);
  assert.equal(c.renderVals().sortOpen, true);
  c.renderVals().closeMenus();
  assert.equal(c.renderVals().anyMenu, false);
  c.renderVals().viewToggle();
  c.renderVals().views[1].pick();
  assert.equal(c.renderVals().panes[0].list, true);
  assert.equal(c.renderVals().anyMenu, false);
});

test('create, rename, copy, cut, paste, and delete with a confirmation', () => {
  const c = fresh(), v = () => c.renderVals();
  v().newDir();
  assert.ok(names(c, 'left').includes('Новая папка'));
  const row = () => v().panes[0].rows.find((r) => r.editing);
  row().typing({ target: { value: 'Архив' } });
  row().keys({ key: 'Enter' });
  assert.ok(names(c, 'left').includes('Архив') && !v().panes[0].rows.some((r) => r.editing));
  v().newFile();
  assert.ok(names(c, 'left').includes('Новый текстовый документ.txt'));
  row().keys({ key: 'Escape' });
  v().panes[0].rows.find((r) => r.name === 'notes.txt').pick({});
  v().copy();
  v().panes[0].rows.find((r) => r.name === 'Архив').open();
  v().paste();
  v().paste();
  assert.deepEqual(names(c, 'left').sort(), ['notes (2).txt', 'notes.txt']);
  v().panes[0].rows.find((r) => r.name === 'notes (2).txt').pick({});
  v().cut();
  v().panes[0].up();
  v().paste();
  assert.ok(names(c, 'left').includes('notes (2).txt'));
  v().panes[0].rows.find((r) => r.name === 'notes (2).txt').pick({});
  v().del();
  assert.equal(v().hasConfirm, true);
  assert.match(v().confirmText, /Удалить 1 элемент\?/);
  v().confirmNo();
  assert.ok(names(c, 'left').includes('notes (2).txt'));
  v().del();
  v().confirmYes();
  assert.ok(!names(c, 'left').includes('notes (2).txt'));
  done(c);
});

test('a copy and a move to the other panel show progress, then the files are there', () => {
  const c = fresh(), v = () => c.renderVals();
  v().panes[0].rows.find((r) => r.name === 'logo.svg').pick({});
  v().copyOther();
  assert.equal(v().hasXfer, true);
  assert.match(v().xferText, /^Копирование: 1 элемент → web-01/);
  for (let i = 0; i < 12 && c.state.xfer; i++) c.tick();
  assert.ok(names(c, 'right').includes('logo.svg'));
  assert.ok(names(c, 'left').includes('logo.svg'));
  v().panes[0].rows.find((r) => r.name === 'notes.txt').pick({});
  v().moveOther();
  assert.match(v().xferText, /^Перемещение/);
  for (let i = 0; i < 12 && c.state.xfer; i++) c.tick();
  assert.ok(names(c, 'right').includes('notes.txt'));
  assert.ok(!names(c, 'left').includes('notes.txt'));
  done(c);
});

test('nothing selected: no transfer; the toggle goes between the two layouts', () => {
  const c = fresh();
  c.renderVals().panes[0].toRight();
  assert.equal(c.renderVals().hasXfer, false);
  done(c);
  c.renderVals().toggleTwo();
  let v = c.renderVals();
  assert.equal(v.panes.length, 1);
  assert.equal(v.panes[0].id, 'right');
  assert.ok(v.tree.length > 10);
  assert.equal(v.twoLabel, 'Две панели');
  c.renderVals().toggleTwo();
  v = c.renderVals();
  assert.equal(v.panes.length, 2);
  assert.deepEqual(v.tree, []);
});

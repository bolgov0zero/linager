// Run with: node --test src/lib/multi-server.test.mjs
// The application may be connected to several Linager servers: a call names its server in the path, the stream of events is one per
// server, the choices of a server are kept under its id, a window is tied to its server, and the transfers name both servers.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { at, forServer, getActiveServer, setActiveServer, withServer } from './server-ctx.ts';
import { getServerPref, serverKey, setServerPref } from './prefs.ts';
import { subscribeLive } from './live.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('a call names its server in the path; with none named it keeps the path of one server', () => {
  setActiveServer('');
  assert.equal(at('api/me'), 'api/me');
  assert.equal(at('api/me', '0123456789abcdef'), 's/0123456789abcdef/api/me');
  setActiveServer('aaaaaaaaaaaaaaaa');
  assert.equal(at('api/servers'), 's/aaaaaaaaaaaaaaaa/api/servers');
  assert.equal(getActiveServer(), 'aaaaaaaaaaaaaaaa');
  setActiveServer('');
});

test('withServer and forServer start the calls of a function on one server and put the active one back', () => {
  setActiveServer('aaaaaaaaaaaaaaaa');
  const seen = [];
  const calls = { where: () => { seen.push(getActiveServer()); return getActiveServer(); }, async later() { seen.push(getActiveServer()); await 0; return 1; } };
  assert.equal(withServer('bbbbbbbbbbbbbbbb', calls.where), 'bbbbbbbbbbbbbbbb');
  assert.equal(getActiveServer(), 'aaaaaaaaaaaaaaaa', 'the active server is back after the call');
  const b = forServer('cccccccccccccccc', calls);
  assert.equal(b.where(), 'cccccccccccccccc');
  void b.later();
  assert.deepEqual(seen, ['bbbbbbbbbbbbbbbb', 'cccccccccccccccc', 'cccccccccccccccc']);
  assert.equal(getActiveServer(), 'aaaaaaaaaaaaaaaa');
  // a call that throws puts it back too
  assert.throws(() => withServer('dddddddddddddddd', () => { throw new Error('x'); }));
  assert.equal(getActiveServer(), 'aaaaaaaaaaaaaaaa');
  setActiveServer('');
});

test('api.ts sends every call, stream, socket, upload and download path through at()', () => {
  const api = read('./api.ts');
  assert.match(api, /fetch\(at\(path, server\)/);
  assert.match(api, /'X-CSRF-Token': csrfOf\(server\)/);
  assert.match(api, /xhr\.open\('POST', at\(`api\/servers/);
  assert.equal([...api.matchAll(/new URL\(at\(`api\/servers/g)].length, 6, 'the six WebSockets');
  assert.match(api, /fileDownloadUrl: [^\n]*=> at\(/);
  assert.match(api, /fileZipUrl: [^\n]*=> at\(/);
  assert.match(api, /fileDownloadPath: [^\n]*=> at\(/);
  assert.doesNotMatch(api, /new URL\(`api\//, 'no socket may skip the server');
  // the token of a sign-in is kept for each server
  assert.match(api, /csrfs\.set\(server, s\.csrf\)/);
});

class FakeSource {
  static all = [];
  listeners = {};
  closed = false;
  constructor(url) {
    this.url = url;
    FakeSource.all.push(this);
  }
  addEventListener(type, fn) {
    (this.listeners[type] ??= []).push(fn);
  }
  emit(type) {
    for (const fn of this.listeners[type] ?? []) fn();
  }
  close() {
    this.closed = true;
  }
}
globalThis.EventSource = FakeSource;

test('every server has a stream of its own: its events reach its subscribers only, and the last of them closes it', () => {
  FakeSource.all.length = 0;
  setActiveServer('');
  const got = [];
  const stopA1 = subscribeLive(() => got.push('A1'), ['devices'], 'aaaaaaaaaaaaaaaa');
  const stopA2 = subscribeLive(() => got.push('A2'), ['devices'], 'aaaaaaaaaaaaaaaa');
  const stopB = subscribeLive(() => got.push('B'), ['devices'], 'bbbbbbbbbbbbbbbb');
  assert.deepEqual(FakeSource.all.map((s) => s.url), ['s/aaaaaaaaaaaaaaaa/api/live', 's/bbbbbbbbbbbbbbbb/api/live']);
  FakeSource.all[0].emit('devices');
  assert.deepEqual(got, ['A1', 'A2']);
  got.length = 0;
  FakeSource.all[1].emit('devices');
  assert.deepEqual(got, ['B']);
  stopA1();
  assert.equal(FakeSource.all[0].closed, false);
  stopA2();
  assert.equal(FakeSource.all[0].closed, true);
  assert.equal(FakeSource.all[1].closed, false, 'the other server keeps its stream');
  stopB();
  assert.equal(FakeSource.all[1].closed, true);
  // with no server named, the stream is the one of the active server
  setActiveServer('cccccccccccccccc');
  const stop = subscribeLive(() => undefined, ['devices']);
  assert.equal(FakeSource.all.at(-1).url, 's/cccccccccccccccc/api/live');
  stop();
  setActiveServer('');
});

test('the choices of a server are kept under its id; one made before several servers is read until the server has its own', () => {
  assert.equal(serverKey('aaaaaaaaaaaaaaaa', 'linager.x'), 'aaaaaaaaaaaaaaaa:linager.x');
  assert.equal(serverKey('', 'linager.x'), 'linager.x');
  globalThis.fetch = () => Promise.resolve({ ok: true });
  const store = new Map([['linager.folded', '[1]']]);
  globalThis.localStorage = { getItem: (k) => store.get(k) ?? null, setItem: (k, v) => store.set(k, v) };
  assert.equal(getServerPref('aaaaaaaaaaaaaaaa', 'linager.folded'), '[1]', 'the old choice');
  setServerPref('aaaaaaaaaaaaaaaa', 'linager.folded', '[7]');
  assert.equal(getServerPref('aaaaaaaaaaaaaaaa', 'linager.folded'), '[7]');
  assert.equal(getServerPref('bbbbbbbbbbbbbbbb', 'linager.folded'), '[1]', 'the other server still has the old one');
});

test('a window is tied to its server: the route carries it, the application opens it for that server', () => {
  const app = read('../App.svelte');
  assert.match(app, /srv: q\.get\('srv'\) \?\? ''/);
  assert.match(app, /setActiveServer\(id\)/);
  assert.match(app, /win\?\.srv \|\| s\.profile\?\.id/);
  const native = read('./native.ts');
  assert.match(native, /openWindow: async \([^)]*server = getActiveServer\(\)\)/);
  assert.match(native, /POST', 'window', \{ kind, id, title, arg, fresh, server \}/);
  for (const call of ['web/open', 'web/browser', 'tcp/open', 'tcp/close', 'web/close']) assert.match(native, new RegExp(`'${call}', \\{ server: getActiveServer\\(\\)`));
});

test('the transfers name the Linager server and the sign-in of each side', () => {
  const dual = read('./server/FilesDual.svelte');
  assert.match(dual, /server: linager, csrf: getCsrf\(linager\)/);
  assert.match(dual, /server: peerAt\.server, csrf: getCsrf\(peerAt\.server\)/);
  const pane = read('./server/FilesPane2.svelte');
  assert.match(pane, /`s:\$\{s\.sid\}:\$\{s\.id\}`/, 'a machine is chosen by its server and its id');
  assert.match(pane, /header: true/, 'a server is the caption of its machines when there are several');
});

test('the menu of the servers, the sign-out of one server and the way back are there', () => {
  const shell = read('./Shell.svelte');
  assert.match(shell, /<ServersMenu \{\.\.\.menu\} \/>/);
  assert.doesNotMatch(shell, /onlogout/, 'the sign-out moved into the menu');
  const app = read('../App.svelte');
  for (const f of ['signOut', 'signOutAll', 'switchTo', 'offerMerge', 'lookAtOthers']) assert.match(app, new RegExp(`function ${f}\\b`));
  assert.match(app, /elsewhere=\{otherServer/);
  const ru = JSON.parse(read('./locales/ru.json'));
  const en = JSON.parse(read('./locales/en.json'));
  for (const k of ['srv.menu.title', 'srv.add', 'srv.signoutAll', 'srv.state.pin', 'srv.dup.text', 'srv.back']) assert.ok(ru[k] && en[k], k);
});

test('the Devices, the Console and the Resources read every server and show each one as the top of its tree', () => {
  const dash = read('./Dashboard.svelte');
  assert.match(dash, /const cards = \$derived\(fleet\.cards\)/);
  assert.match(dash, /sectionsOfServers\(heads\.filter/, 'the list is split by server');
  assert.match(dash, /hasModuleFor\(card\.sid, 'terminal'\)/, 'the rights are the ones of the device\'s server');
  assert.match(dash, /forServer\(card\.sid, api\)/, 'a change goes to the server of the device');
  const folders = read('./DashFolders.svelte');
  assert.match(folders, /class="sv-node"/);
  assert.match(folders, /class="sv-node bad t-/, 'a server that is not signed in carries its state');
  const con = read('./console/Console.svelte');
  assert.match(con, /\| \{ k: 'v'; key: string; sid: string; title: string; state: ServerState; count: number \}/);
  assert.match(con, /const whereOf = .*many && !tab\.qs \? serverMark\(tab\.serverId\)/, 'the hint of a tab names its server');
  assert.match(con, /title=\{where \? `\$\{labelOf\(tab\)\} · \$\{where\}`/);
  assert.match(con, /<span class="nm">\{labelOf\(tab\)\}<\/span>/, 'the tab itself has the name of the device only');
  assert.match(con, /adoptServerOnTabs/, 'tabs kept by one server are adopted by it');
  const web = read('./web/WebSection.svelte');
  assert.match(web, /t: 'linager'; sid: string/);
  assert.match(web, /forServer\(r\.sid, api\)\.webDelete\(r\.rid\)/);
  const store = read('./web/store.svelte.ts');
  assert.match(store, /id: mapNum\(sid, r\.id\)/);
  assert.match(store, /server_id: cardId\(sid, r\.server_id\)/);
  // the page of a device is the one of its server
  const app = read('../App.svelte');
  assert.match(app, /<ServerPageHost id=\{page\.id\}/);
  const host = read('./server/ServerPageHost.svelte');
  assert.match(host, /setActiveServer\(at\.server\)/);
});

test('every pane that talks to a server about a device of the lists takes the server out of its id', () => {
  for (const [f, re] of [
    ['./TerminalPane.svelte', /callAt\(id, \(dev\) => openTerminal\(dev/],
    ['./desktop/DesktopSession.svelte', /callAt\(serverId, \(dev\) => desktopSocketUrl\(dev/],
    ['./assistant/AssistantSession.svelte', /callAt\(serverId, \(dev\) => assistantSocketUrl\(dev/],
    ['./assistant/AssistantPane.svelte', /callAt\(serverId, \(dev\) => assistantApi\.sessions\(dev\)\)/],
    ['./Terminal.svelte', /callAt\(server, \(dev\) => serverApi2\.hostUsers\(dev\)\)/],
  ]) assert.match(read(f), re, f);
  const native = read('./native.ts');
  assert.match(native, /const at = splitId\(id\);\s*if \(at\.server\)/, 'a window is opened for the server of the device');
  // a resource and a TCP port go through the server of their tab
  assert.match(read('./web/WebPane.svelte'), /linager = getActiveServer\(\)/);
  assert.match(read('./web/TcpPane.svelte'), /e\.code === 'port_busy'/);
});

import { setServerNames, windowTitle } from './server-names.ts';

test('a window of a device names its server when there are several, and keeps its name with one', () => {
  setServerNames([{ id: 'aaaaaaaaaaaaaaaa', title: 'Office' }]);
  assert.equal(windowTitle('aaaaaaaaaaaaaaaa', 'web-01'), 'web-01');
  setServerNames([{ id: 'aaaaaaaaaaaaaaaa', title: 'Office' }, { id: 'bbbbbbbbbbbbbbbb', title: 'Home' }]);
  assert.equal(windowTitle('aaaaaaaaaaaaaaaa', 'web-01'), 'Office · web-01');
  assert.equal(windowTitle('bbbbbbbbbbbbbbbb', 'nas'), 'Home · nas');
  assert.equal(windowTitle('zzzz', 'x'), 'x', 'a server that is not known adds nothing');
  setServerNames([]);
});

test('Add device chooses its server in the head, Settings chooses it at the top of its list, Application ends with the servers', () => {
  const add = read('./addserver/AddServerModal.svelte');
  assert.match(add, /servers\.list\.filter\(\(s\) => isAdminOn\(s\.id\) \|\| s\.id === target\)/, 'only the servers where the person administers');
  assert.match(add, /disabled=\{s\.state !== 'ok'\}/, 'one that is not signed in is dimmed');
  assert.match(add, /\{#key target\}/, 'another server, the tabs start over');
  assert.match(add, /\{:else\}<small class="mdl-sub">/, 'one server, no choice');
  const win = read('./win/SettingsWindow.svelte');
  assert.match(win, /class="set-srv"/);
  assert.match(win, /\(isAdmin \|\| !s\.admin\) && !\(many && s\.id === 'app'\)/, 'the sections follow the role on the chosen server');
  assert.match(win, /setActiveServer\(id\)/, 'the calls of the window follow the chosen server');
  const app = read('./settings/AppSection.svelte');
  assert.ok(app.trimEnd().endsWith('<ServersBlock />\n</div>'), 'the block of the servers is the last one');
  const block = read('./settings/ServersBlock.svelte');
  assert.match(block, /use:sortable/);
  assert.match(block, /native\.order\(ids\)/);
  assert.match(block, /forServer\(id, api\)\.logout\(\)/);
  for (const l of ['ru', 'en']) {
    const d = JSON.parse(read(`./locales/${l}.json`));
    for (const k of ['srv.block.title', 'srv.block.hint', 'srv.forget.title', 'st.settings.offline', 'st.settings.thisComputer', 'asv.onServer']) assert.ok(d[k], `${l} ${k}`);
  }
});

test('the rows of the tray menu say which server they are of, and the order of the servers is kept by the application', () => {
  const native = read('./native.ts');
  assert.match(native, /order: \(ids: string\[\]\) => call<AppState>\('POST', 'order', \{ ids \}\)/);
  assert.match(native, /tray\?server=/);
  const route = read('./route.svelte.ts');
  assert.match(route, /\(\?:\\\?srv=\(\[0-9a-f\]\*\)\)\?/);
});

test('a server forgotten in the Settings window leaves the top bar of the main window at once', () => {
  const servers = read('./servers.svelte.ts');
  assert.match(servers, /new BroadcastChannel\('linager\.servers'\)/);
  assert.match(servers, /export function announceServers/);
  assert.match(servers, /window\.addEventListener\('focus', fn\)/);
  const block = read('./settings/ServersBlock.svelte');
  for (const call of ['native.forget(id)', 'native.order(ids)', 'native.disconnect(id)']) {
    const i = block.indexOf(call);
    assert.ok(i > 0 && block.indexOf('announceServers()', i) > i && block.indexOf('announceServers()', i) - i < 120, `${call} is announced`);
  }
  const app = read('../App.svelte');
  assert.match(app, /watchServers\(\(\) => void resync\(\)\)/);
  assert.match(app, /!s\.profiles\.some\(\(p\) => p\.id === servers\.current\)\) await enter\(s\)/);
});

test('the page of a device keeps its server when the tab changes, and a page left does not take the server of the next one', () => {
  const page = readFileSync(new URL('./server/ServerPage.svelte', import.meta.url), 'utf8');
  assert.doesNotMatch(page, /openServer\(id\b/, 'a change of page takes the id that names the server');
  assert.match(page, /openServer\(address, it\.key\)/);
  const host = readFileSync(new URL('./server/ServerPageHost.svelte', import.meta.url), 'utf8');
  assert.match(host, /<ServerPage id=\{at\.id\} address=\{id\}/);
  assert.match(host, /mine !== owner/);
});

test('Settings: the choice of the server stands above the search, outside the list that scrolls', () => {
  const win = readFileSync(new URL('./win/SettingsWindow.svelte', import.meta.url), 'utf8');
  const at = win.indexOf('class="set-srv"');
  assert.ok(at > win.indexOf('<nav class="set-nav"') && at < win.indexOf('set-q') && at < win.indexOf('class="set-menu"'));
  assert.doesNotMatch(win, /has-srv|--srv-w/, 'the head of a page needs no room for it any more');
});

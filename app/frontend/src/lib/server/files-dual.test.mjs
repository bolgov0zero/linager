import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { localCrumbs } from './path-crumbs.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the file manager has a second panel: the disk of this computer or another server, a transfer by drag or by the menu', () => {
  const dual = read('./FilesDual.svelte');
  assert.match(dual, /<FilesView[\s\S]*dual=\{\{ on: two, peerReady: two && !!peerAt\.path \}\}/);
  assert.match(dual, /startMove\(from === 'main'/, 'both directions');
  assert.match(dual, /onXferEnd\(\(job\) => \{\s*void finished\(job\)\.finally\(\(\) => void Promise\.all\(\[main\?\.reload\(\), peer\?\.reload\(\)\]\)\);/, 'the folders are read again when a job ends');
  assert.match(dual, /<TransferBar \{id\} server=\{linager\} \/>/);
  for (const f of ['./FilesTab.svelte', '../win/FilesWindow.svelte']) assert.match(read(f), /<FilesDual /, f);
  const view = read('./FilesView.svelte');
  assert.match(view, /draggable="true"/, 'with one panel the rows are dragged onto its folders');
  assert.match(view, /dropFolder\(full, ev\)/);
  for (const f of ['./FilesView.svelte', './FilesPane2.svelte']) {
    const list = read(f);
    assert.match(list, /use:band=\{\{ start: bandStart, pick: bandPick \}\}/, `${f}: selecting with the mouse`);
    assert.match(list, /data-name=\{e\.name\} draggable=\{sel\[e\.name\] \? 'true' : 'false'\}/, `${f}: a row that is not selected is not dragged as a whole`);
    assert.match(list, /<span class="fm-nm" class:dirn=\{[^}]*\} draggable="true">/, `${f}: the name is what drags`);
  }
  assert.match(view, /await confirmAsk\(\{ title: t\('files\.move\.title'\)[\s\S]*await place\('cut'/, 'a move by drag is confirmed');
  const address = read('./FilesAddress.svelte'), bar = read('./FilesBar.svelte');
  for (const k of ['files.back', 'files.forward', 'files.up', 'files.refresh']) assert.match(address, new RegExp(`title=\\{t\\('${k}'\\)\\}`), `${k} is a button of the address row`);
  for (const k of ['files.upload', 'files.download']) assert.match(bar, new RegExp(`title=\\{t\\('${k}'\\)\\}`), `${k} is a button of the bar`);
  assert.match(view, /if \(p\.side !== side\) ondropped\?\.\(p\)/);
  assert.match(view, /readDrop\(e\.dataTransfer\)\.then\(send/, 'files and folders of the system go up');
  const pane = read('./FilesPane2.svelte');
  assert.match(pane, /native\.fsList\(p\)/);
  assert.match(pane, /if \(p\.side === 'main'\) ondropped\(p\)/);
});

test('a server in the left panel has the view of the right one: the same buttons, menu and path line', () => {
  const pane = read('./FilesPane2.svelte');
  assert.match(pane, /\{#key `\$\{linager\}:\$\{serverId\}`\}\s*<FilesView [\s\S]*side="peer" source=\{sources\}/, 'the left panel offers other places from the address');
  assert.match(pane, /dual=\{\{ on: true, peerReady: ready \}\}/, 'no tree and fewer columns with two panels');
  const view = read('./FilesView.svelte');
  assert.match(view, /\{#if !dual\?\.on\}<div class="fm-tree">/, 'the tree is there with one panel only');
  assert.match(view, /const wide = \$derived\(!dual\?\.on && view === 'details'\)/, 'the type, the rights and the owner are for one panel');
  assert.match(view, /side === 'main' \? 'files\.menu\.transfer' : 'files\.menu\.transferBack'/, 'the menu names the panel the files go to');
  assert.equal((view.match(/onchange\?\.\(\)/g) ?? []).length, 7, 'new, rename, delete, paste, upload, properties, zip');
});

test('the path line of the disk of this computer', () => {
  assert.deepEqual(localCrumbs('/', '/'), [{ name: '/', path: '/' }]);
  assert.deepEqual(localCrumbs('/Users/anna', '/'), [{ name: '/', path: '/' }, { name: 'Users', path: '/Users' }, { name: 'anna', path: '/Users/anna' }]);
  assert.deepEqual(localCrumbs('C:\\Users\\anna', '\\'), [{ name: 'C:', path: 'C:\\' }, { name: 'Users', path: 'C:\\Users' }, { name: 'anna', path: 'C:\\Users\\anna' }]);
  assert.match(read('./FilesPane2.svelte'), /localCrumbs\(path, sep\)/);
});

test('a transfer is a job of the application: started with the token of the sign-in, watched by polling, a name that is there is asked about', () => {
  const store = read('../files-xfer.svelte.ts');
  assert.match(store, /csrf: m\.from\.csrf \?\? m\.to\.csrf \?\? getCsrf\(\)/, 'each side may carry the token of its own server');
  assert.match(store, /policy: 'ask'/);
  assert.match(store, /setTimeout\(\(\) => void poll\(\), 600\)/);
  const bar = read('./TransferBar.svelte');
  assert.match(bar, /answerJob\(waiting\.id, action, all\)/);
  assert.match(bar, /onclose=\{\(\) => void cancelJob\(waiting\.id\)\}/, 'closing the question stops the job');
  assert.match(bar, /files\.xfer\.all/);
  const native = read('../native.ts');
  for (const f of ['fs/home', 'fs/list?path=', 'fs/mkdir', "'xfer'", '`xfer/${id}/resolve`', '`xfer/${id}`']) assert.ok(native.includes(f), f);
});

test('the texts of the two panels are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['files.dual.on', 'files.dual.off', 'files.peer.local', 'files.peer.same', 'files.menu.transfer', 'files.menu.transferBack', 'files.xfer.planning', 'files.xfer.running', 'files.xfer.waiting', 'files.xfer.done', 'files.xfer.doneSkipped', 'files.xfer.failed', 'files.xfer.cancelled', 'files.xfer.cancel', 'files.xfer.remove', 'files.xfer.conflict', 'files.xfer.new', 'files.xfer.old', 'files.xfer.skip', 'files.xfer.all']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('messages and progress of the file manager float at the bottom of the panel and move nothing', () => {
  const view = read('./FilesView.svelte');
  const float = view.indexOf('<div class="fm-float">');
  assert.ok(float > view.indexOf('<div class="fm-split">'), 'after the list, not above it');
  assert.ok(view.indexOf('class="fm-toast"') > float && view.indexOf('class="fm-work"') > float);
  assert.doesNotMatch(view, /<div class="fm-note"[ >]/, 'no line above the list');
  assert.match(read('../../app.css'), /\.fm-float\{position:absolute;/);
});

test('the bar of commands is common to both panels and works on the active one', () => {
  const dual = read('./FilesDual.svelte');
  assert.match(dual, /<FilesBar \{api\} \{pane\}/);
  assert.match(dual, /const side = \$derived\(two \? active : 'main'\)/, 'with one panel only the right one is there');
  assert.match(dual, /onpointerdowncapture=\{\(\) => \(active = 'peer'\)\}/);
  assert.match(dual, /onpointerdowncapture=\{\(\) => \(active = 'main'\)\}/);
  assert.match(dual, /class:fm-act=\{two && active === 'main'\}/, 'the frame of the active one: with two panels');
  const bar = read('./FilesBar.svelte');
  for (const c of ['cutChosen', 'copyChosen', 'pasteHere', 'renameChosen', 'removeChosen', 'createNew', 'chooseFiles', 'downloadChosen', 'showProps']) assert.match(bar, new RegExp(`api\\?\\.${c}\\(`), c);
  // the disk of this computer has no renaming, deleting, clipboard, upload or download: the buttons are disabled there
  assert.match(bar, /const server = \$derived\(pane\?\.kind === 'server'\)/);
  for (const k of ['files.menu.cut', 'files.menu.paste', 'files.menu.rename', 'files.delete', 'files.upload', 'files.download']) {
    assert.match(bar, new RegExp(`title=\\{t\\('${k}'\\)\\}[^\\n]*disabled=\\{!server`), `${k} needs a server`);
  }
  assert.doesNotMatch(bar, /Терминал|terminal/i, 'no button of a terminal');
  for (const f of ['./FilesView.svelte', './FilesPane2.svelte']) {
    const src = read(f);
    for (const c of ['cutChosen', 'copyChosen', 'pasteHere', 'renameChosen', 'removeChosen', 'createNew', 'chooseFiles', 'downloadChosen', 'showProps', 'setSort', 'setQuery']) assert.ok(src.includes(`export function ${c}(`) || src.includes(`export const ${c} =`), `${f}: ${c}`);
  }
});

test('the right panel is always the server of the window, the left one chooses its place from the address', () => {
  assert.doesNotMatch(read('./FilesView.svelte'), /CustomSelect/);
  const pane = read('./FilesPane2.svelte');
  assert.match(pane, /<FilesAddress \{root\}[\s\S]*sources=\{sources\}/);
  assert.match(pane, /hint: same \? t\('files\.peer\.same'\) : undefined/, 'the machine of the window is offered too, marked');
  const address = read('./FilesAddress.svelte');
  assert.match(address, /\{#if sources\}<button[^>]*fa-dd/, 'the arrow of the source is only where there are sources');
  assert.match(address, /foldCrumbs\(crumbs, keep\)/);
  assert.match(read('./FilesView.svelte'), /keep=\{dual\?\.on \? 2 : 8\}/, 'two panels fold the way early');
});

test('Move copies first and removes at the source only when the job ended well and skipped nothing, after a question', () => {
  const dual = read('./FilesDual.svelte');
  assert.match(dual, /await confirmAsk\(\{ title: t\('files\.xmove\.title'\)[\s\S]*danger: true \}\);\s*if \(ok\) await move\(from, names, true\)/);
  assert.match(dual, /if \(job\.state !== 'done' \|\| job\.skipped > 0\) return showToast\(t\('files\.xmove\.kept'\)\)/);
  assert.match(dual, /pane\?\.kind !== 'server'\) return/, 'only what is on a server is moved');
  assert.match(dual, /moving\.delete\(job\.id\)/, 'a job is judged once');
});

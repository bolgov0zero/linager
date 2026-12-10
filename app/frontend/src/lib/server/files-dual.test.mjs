import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { localCrumbs } from './path-crumbs.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the file manager has a second panel: the disk of this computer or another server, a transfer by drag or by the menu', () => {
  const dual = read('./FilesDual.svelte');
  assert.match(dual, /<FilesView[\s\S]*dual=\{\{ on: two, toggle, peerReady: two && !!peerAt\.path \}\}/);
  assert.match(dual, /startMove\(from === 'main'/, 'both directions');
  assert.match(dual, /onXferEnd\(\(\) => void Promise\.all\(\[main\?\.reload\(\), peer\?\.reload\(\)\]\)\)/, 'the folders are read again when a job ends');
  assert.match(dual, /<TransferBar \/>/);
  for (const f of ['./FilesTab.svelte', '../win/FilesWindow.svelte']) assert.match(read(f), /<FilesDual /, f);
  const view = read('./FilesView.svelte');
  assert.match(view, /draggable="true"/, 'with one panel the rows are dragged onto its folders');
  assert.match(view, /dropFolder\(full, ev\)/);
  for (const f of ['./FilesView.svelte', './FilesPane2.svelte']) {
    const list = read(f);
    assert.match(list, /use:band=\{\{ start: bandStart, pick: bandPick \}\}/, `${f}: selecting with the mouse`);
    assert.match(list, /data-name=\{e\.name\} draggable=\{sel\[e\.name\] \? 'true' : 'false'\}/, `${f}: a row that is not selected is not dragged as a whole`);
    assert.match(list, /<span class="fm-nm" draggable="true">/, `${f}: the name is what drags`);
  }
  assert.match(view, /await confirmAsk\(\{ title: t\('files\.move\.title'\)[\s\S]*await place\('cut'/, 'a move by drag is confirmed');
  for (const k of ['files.up', 'files.newFolder', 'files.newFile', 'files.upload']) assert.ok(view.includes(`title={t('${k}')}`) && !view.includes(`{t('${k}')}{/if}`), `${k} is an icon`);
  assert.match(view, /if \(p\.side !== side\) ondropped\?\.\(p\)/);
  assert.match(view, /readDrop\(e\.dataTransfer\)\.then\(send/, 'files and folders of the system go up');
  const pane = read('./FilesPane2.svelte');
  assert.match(pane, /native\.fsList\(p\)/);
  assert.match(pane, /if \(p\.side === 'main'\) ondropped\(p\)/);
});

test('a server in the left panel has the view of the right one: the same buttons, menu and path line', () => {
  const pane = read('./FilesPane2.svelte');
  assert.match(pane, /\{#key serverId\}\s*<FilesView [\s\S]*side="peer" lead=\{choice\}/);
  assert.match(pane, /dual=\{\{ on: true, peerReady: ready \}\}/, 'no button of the second panel here: there is no toggle');
  const view = read('./FilesView.svelte');
  assert.match(view, /\{#if dual\?\.toggle\}/);
  assert.match(view, /const split = \$derived\(!!lead \|\| !!dual\?\.on\)/, 'with two panels both are headed alike');
  assert.match(view, /\{#if split\}<div class="fm-note pe-path">\{@render way\(\)\}/);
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
  assert.match(store, /csrf: getCsrf\(\)/);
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

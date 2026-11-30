import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the file manager has a second panel: the disk of this computer or another server, a transfer by drag or by the menu', () => {
  const dual = read('./FilesDual.svelte');
  assert.match(dual, /<FilesView[\s\S]*dual=\{\{ on: two, toggle, peerReady: two && !!peerAt\.path \}\}/);
  assert.match(dual, /startMove\(from === 'main'/, 'both directions');
  assert.match(dual, /onXferEnd\(\(\) => void Promise\.all\(\[main\?\.reload\(\), peer\?\.reload\(\)\]\)\)/, 'the folders are read again when a job ends');
  assert.match(dual, /<TransferBar \/>/);
  for (const f of ['./FilesTab.svelte', '../win/FilesWindow.svelte']) assert.match(read(f), /<FilesDual /, f);
  const view = read('./FilesView.svelte');
  assert.match(view, /draggable=\{dual\?\.peerReady \? 'true' : undefined\}/, 'rows are dragged only when there is a place to drag to');
  assert.match(view, /label: t\('files\.menu\.transfer'\)/);
  assert.match(view, /if \(p\.side === 'peer'\) ondropped\?\.\(p\)/);
  assert.match(view, /\|\| e\.dataTransfer\?\.files|sendFiles\(\[\.\.\.\(e\.dataTransfer\?\.files \?\? \[\]\)\]\)/, 'files of the system still go up');
  const pane = read('./FilesPane2.svelte');
  assert.match(pane, /native\.fsList\(p\)/);
  assert.match(pane, /serverApi2\.files\(serverId, p\)/);
  assert.match(pane, /if \(p\.side === 'main'\) ondropped\(p\)/);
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

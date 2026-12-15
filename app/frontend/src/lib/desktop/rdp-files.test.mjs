// Run with: node --test src/lib/desktop/rdp-files.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { FILES_AUTO, FILES_COUNT, FILES_MAX, collectPasted, limitOf, relOf, remotePlan, summarize } from './rdp-files.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the path of an item of a copy: backslashes of the wire become slashes', () => {
  assert.equal(relOf({ name: 'a.txt', size: 1 }), 'a.txt');
  assert.equal(relOf({ name: 'b.txt', path: 'docs\\images', size: 1 }), 'docs/images/b.txt');
  assert.equal(relOf({ name: 'images', path: 'docs', size: 0, isDirectory: true }), 'docs/images');
});

test('what a copy holds, and what may be moved', () => {
  const list = [{ name: 'd', size: 0, isDirectory: true }, { name: 'a', size: 10 }, { name: 'b', size: 5 }];
  assert.deepEqual(summarize(list), { files: 2, bytes: 15, first: 'a' });
  assert.deepEqual(summarize([]), { files: 0, bytes: 0, first: '' });
  assert.equal(limitOf(list), '');
  assert.equal(limitOf([{ name: 'big', size: FILES_MAX + 1 }]), 'size');
  assert.equal(limitOf(Array.from({ length: FILES_COUNT + 1 }, (_, i) => ({ name: String(i), size: 1 }))), 'count');
  // folders carry no bytes
  assert.equal(limitOf([{ name: 'd', size: FILES_MAX * 2, isDirectory: true }]), '');
});

test('a copy made on the remote computer: small is taken, bigger is asked about, too big is left', () => {
  assert.equal(remotePlan(0), 'take');
  assert.equal(remotePlan(FILES_AUTO), 'take');
  assert.equal(remotePlan(FILES_AUTO + 1), 'ask');
  assert.equal(remotePlan(FILES_MAX), 'ask');
  assert.equal(remotePlan(FILES_MAX + 1), 'skip');
});

test('pasted files: plain files as they are, folders walked through with their structure', async () => {
  const f1 = { name: 'a.txt', size: 1, lastModified: 5 };
  const plain = { items: [{ kind: 'file', webkitGetAsEntry: () => ({ isFile: true, isDirectory: false, name: 'a.txt' }) }], files: [f1] };
  assert.deepEqual(await collectPasted(plain), [{ file: f1, name: 'a.txt', size: 1, lastModified: 5 }]);
  const inner = { name: 'in.md', size: 2, lastModified: 7 };
  const file = (f) => ({ isFile: true, isDirectory: false, name: f.name, file: (ok) => ok(f) });
  const dir = (name, kids) => {
    let given = false;
    return { isFile: false, isDirectory: true, name, createReader: () => ({ readEntries: (ok) => { ok(given ? [] : kids); given = true; } }) };
  };
  const tree = { items: [{ kind: 'file', webkitGetAsEntry: () => dir('top', [file(inner), dir('sub', [file({ name: 'x', size: 3, lastModified: 1 })])]) }], files: [] };
  const got = await collectPasted(tree);
  assert.deepEqual(got.map((x) => [x.name, x.path ?? '', !!x.isDirectory]), [['top', '', true], ['in.md', 'top', false], ['sub', 'top', true], ['x', 'top\\sub', false]]);
  // a browser with no entries: the files the event has
  const none = { items: [{ kind: 'file' }], files: [f1] };
  assert.equal((await collectPasted(none)).length, 1);
});

test('the remote desktop moves files: the client of the session, the paste event, the application and the audit', () => {
  const s = read('./DesktopSession.svelte');
  assert.match(s, /hasModule\('files'\) && rdp\.RdpFileTransferProvider/, 'only for who has the module files');
  assert.match(s, /ui\.enableFileTransfer\(files\);[\s\S]*\.configBuilder\(\)/, 'the transfer is enabled before the connection is made');
  assert.match(s, /e\.stopImmediatePropagation\(\);\s*if \(viaMeta\) metaUsed = true;\s*void pasteMaybeFiles\(e, viaMeta\)/, 'the key is kept from the client but not from the browser, and falls back to the text paste');
  assert.match(s, /ev\.clipboardData\.files\.length === 0[\s\S]*void sendFiles\(ev\.clipboardData\)/);
  assert.match(s, /files\.on\('files-available'/);
  assert.match(s, /native\.clipFilesStart\(\)[\s\S]*native\.clipFilesCommit\(token\)/);
  assert.match(s, /desktopApi\.filesReport\(serverId, 'up'/);
  assert.match(s, /desktopApi\.filesReport\(serverId, 'down'/);
  assert.match(s, /onUploadStarted: \(\) => ui\?\.setEnableAutoClipboard\(false\)/);
  const n = read('../native.ts');
  assert.match(n, /app\/clipfiles\/\$\{token\}\?path=/);
  const pkg = JSON.parse(readFileSync(new URL('../../../package.json', import.meta.url), 'utf8'));
  assert.equal(pkg.dependencies['@devolutions/iron-remote-desktop-rdp'], '0.8.0');
  assert.equal(pkg.dependencies['@devolutions/iron-remote-desktop'], '0.12.0');
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['desk.files.sending', 'desk.files.sent', 'desk.files.copied', 'desk.files.failed', 'desk.files.tooMany', 'desk.files.tooBig', 'desk.files.tooBigRemote', 'desk.files.askTitle', 'desk.files.ask', 'desk.files.askOk']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('a paste looks at the clipboard of the system through the application, in the RDP window', () => {
  const clip = read('./rdp-clip.ts');
  assert.match(clip, /native\.clipFilesRead\(\)/);
  assert.match(clip, /native\.clipFilesFetch\(r\.id, i\)/);
  assert.match(clip, /new Error\(bad\)/);
  const desk = read('./DesktopSession.svelte');
  assert.match(desk, /clipboardFilesOfThisComputer\(\)/);
  assert.match(desk, /void pasteMaybeFiles\(e, viaMeta\)/);
  assert.ok(!desk.includes('.timer'), 'no timer of the old paste wait');
  // the paste key goes to the remote computer when it has the file list (its answer), not on a guess of the time
  assert.match(desk, /\.on\('format-list-response'/);
  assert.ok(!read('../assistant/AssistantSession.svelte').includes('clipFiles'), 'the Assistant has no files through the clipboard');
});

test('a paste without its key (the menu, the context menu) is the same paste, and the menu has an item of its own for the files', () => {
  const desk = read('./DesktopSession.svelte');
  assert.match(desk, /if \(!pasteWait && Date\.now\(\) - lastPasteKey > 1500\)/, 'the paste event of the key itself is not a second paste');
  assert.match(desk, /export async function pasteFilesNow\(\)/);
  assert.match(desk, /showToast\(t\('desk\.files\.noneHere'\)\)/, 'it says when the clipboard holds no files');
  assert.match(read('./DesktopPane.svelte'), /\.\.\.\(files \? \[\{ key: 'files'[^\n]*pasteFilesNow\(\)/);
});

test('no blue frame around the remote screen: the line the client draws is switched off in its shadow root', () => {
  const desk = read('./DesktopSession.svelte');
  assert.match(desk, /await ready;\s*hideCaptureFrame\(element\);/);
  assert.match(desk, /\.capturing-inputs,canvas:focus\{outline:none!important\}/);
  // a new version of the client that renames the class would bring the frame back unnoticed
  assert.match(read('../../../node_modules/@devolutions/iron-remote-desktop/iron-remote-desktop.js'), /\.capturing-inputs/);
});

test('files wait for a paste with the mouse: offered when the window gets the focus or is clicked, once, never the ones that came from the remote computer', () => {
  const desk = read('./DesktopSession.svelte');
  assert.match(desk, /async function offerWaiting\(loud: boolean\)/);
  assert.match(desk, /if \(r\.own \|\| r\.items\.length === 0\) return;/, 'the files of the remote computer are not sent back');
  assert.match(desk, /if \(sig === announcedSig\) return;/, 'offered once');
  assert.match(desk, /r\.total > FILES_AUTO/, 'only the quick ones are fetched without being asked');
  assert.match(desk, /void sendPasted\(await pastedOfReading\(r\), false\)/, 'no paste key follows');
  assert.match(desk, /window\.addEventListener\('focus', onWindowFocus\)/);
  assert.match(desk, /'mousedown', onScreenDown/);
  assert.match(desk, /if \(quietUpload && er\.direction === 'upload'\) return;/, 'a wait that ends in nothing is no error');
  for (const l of ['ru', 'en']) assert.ok(JSON.parse(read(`../locales/${l}.json`))['desk.files.bigMouse'], l);
});

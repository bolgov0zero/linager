// Run with: node --test src/lib/keys/open-vault.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, existsSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the open vault is a list and the chosen key beside it, changed there with no window over the window', () => {
  const v = read('./KeyVault.svelte');
  assert.match(v, /class="kv-left"/);
  assert.match(v, /<div class="kvault">/); // ".kv" is the class of something else
  assert.match(v, /<KeyForm entry=\{edited\} onsaved=\{saved\} oncancel=\{cancel\} bind:dirty \/>/);
  assert.doesNotMatch(v, /Modal|confirmAsk/);
  for (const gone of ['./KeyEditModal.svelte', './KeyBindModal.svelte']) assert.equal(existsSync(new URL(gone, import.meta.url)), false, gone);
});

test('a changed key is not lost by a slip: another key, the cross and the lock are held', () => {
  const v = read('./KeyVault.svelte');
  assert.match(v, /export function mayLeave\(\): boolean \{\s*if \(!editing \|\| !dirty\) return true;/);
  assert.match(v, /function go\(id: string, edit: string\): void \{\s*if \(!mayLeave\(\)\) return;/);
  const w = read('./KeysModal.svelte');
  assert.match(w, /if \(!\$vault \|\| \(list\?\.mayLeave\(\) \?\? true\)\) onclose\(\);/);
  assert.match(w, /async function closeAsk\(\): Promise<void> \{\s*if \(!\(list\?\.mayLeave\(\) \?\? true\)\) return;/);
});

test('a key is removed after a question, and a password is shown only when asked for', () => {
  const v = read('./KeyVault.svelte');
  assert.match(v, /class="kv-ask" role="alertdialog"/);
  assert.match(v, /revealed \? current\.password : current\.password \? '••••••••••' : '—'/);
  assert.match(v, /asking = false;\s*revealed = false;/); // another key hides it again
  assert.match(v, /copySecret\(`\$\{e\.id\}\$\{what\}`/); // taken out of the clipboard as from the panel of a form
});

test('the words of the open vault are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const d = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['keys.edit.unsaved', 'keys.delete.text', 'keys.info', 'keys.copy.login', 'keys.copy.pass', 'keys.note', 'keys.note.none']) assert.ok(d[k], `${l} ${k}`);
  }
});

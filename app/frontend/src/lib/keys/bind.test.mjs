// Run with: node --test src/lib/keys/bind.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { bindables, fitBinding } from './bind.ts';
import { sectionsFor } from './vault.ts';

const dir = {
  servers: [
    { id: 's-win-rdp', name: 'WinRDP', group_id: 1, rdp: true, asst: true },
    { id: 's-win-nordp', name: 'WinNoRDP', group_id: 1, rdp: false, asst: true },
    { id: 's-lin-gui', name: 'LinGui', group_id: 2, rdp: false, asst: true },
    { id: 's-lin', name: 'Lin', group_id: null, rdp: false, asst: false },
  ],
  resources: [
    { id: 'web:1', name: 'Grafana', group_id: 2, server_id: 's-lin' },
    { id: 'web:2', name: 'Switch', group_id: null, server_id: 's-lin' },
  ],
  groups: [{ id: 1, name: 'win', parent_id: null }, { id: 2, name: 'lin', parent_id: null }],
};
const ids = (l) => l.map((x) => x.id);

test('what a key may be bound to depends on its type; the folders are always all of them', () => {
  assert.deepEqual(ids(bindables(dir, { type: 'rdp' })), ['s-win-rdp']); // only the servers that offer RDP
  assert.deepEqual(ids(bindables(dir, { type: 'uac' })), ['s-win-rdp', 's-win-nordp', 's-lin-gui']); // the Assistant, RDP sessions are seen in it too
  assert.deepEqual(ids(bindables(dir, { type: 'web' })), ['web:1', 'web:2']); // only the resources
  assert.equal(bindables(dir, { type: 'any' }).length, 4); // "any" fits every server
  const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');
  assert.doesNotMatch(src('./KeyBindModal.svelte'), /dir\.groups\.filter/); // no filter of the folders
});

test('the binding after a change of the type: what the new type cannot be bound to goes, what the panel forgot stays', () => {
  const refs = [{ id: 's-win-rdp', name: 'a' }, { id: 's-lin', name: 'b' }, { id: 'gone-server', name: 'c' }, { id: 'web:1', name: 'd' }];
  assert.deepEqual(ids(fitBinding(refs, dir, { type: 'rdp' })), ['s-win-rdp', 'gone-server']);
  assert.deepEqual(ids(fitBinding(refs, dir, { type: 'web' })), ['gone-server', 'web:1']);
  assert.deepEqual(ids(fitBinding(refs, dir, { type: 'any' })), ['s-win-rdp', 's-lin', 'gone-server']);
});

test('a key bound to a web resource is for that resource; a key bound to its server (made before) still is', () => {
  const known = { servers: new Set(['s-lin', 'web:1', 'web:2']), groups: new Set() };
  const key = (id, servers) => ({ id, name: id, type: 'web', groups: [], servers, login: 'u', domain: '', password: 'p', note: '' });
  const entries = [key('one', [{ id: 'web:1', name: 'Grafana' }]), key('two', [{ id: 'web:2', name: 'Switch' }]), key('legacy', [{ id: 's-lin', name: 'Lin' }]), key('all', [])];
  const s = sectionsFor(entries, { serverId: 's-lin', resourceId: 1, groupId: null }, known, 'web');
  assert.deepEqual(s.here.map((e) => e.id).sort(), ['legacy', 'one']);
  assert.deepEqual(s.all.map((e) => e.id), ['all']);
  assert.deepEqual(s.other.map((e) => e.id), ['two']);
});

test('the dialog of a binding says what it shows, in both languages', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(readFileSync(new URL(`../locales/${l}.json`, import.meta.url), 'utf8'));
    for (const ty of ['rdp', 'uac', 'web', 'any', 'multi']) for (const k of [`keys.bindModal.only.${ty}`, `keys.bindModal.empty.${ty}`]) assert.ok(j[k], `${l} ${k}`);
  }
  const edit = readFileSync(new URL('./KeyEditModal.svelte', import.meta.url), 'utf8');
  assert.match(edit, /<KeyBindModal \{dir\} \{kind\}/);
  assert.match(edit, /onclick=\{\(\) => toggleUse\(u\)\}/);
  assert.match(edit, /onclick=\{chooseAny\}/);
  assert.match(readFileSync(new URL('../web/WebPane.svelte', import.meta.url), 'utf8'), /<KeyPanel serverId=\{r\?\.server_id \?\? ''\} resourceId=\{resId\}/);
  assert.match(readFileSync(new URL('./KeyPanel.svelte', import.meta.url), 'utf8'), /sectionsFor\(\$vault\.entries, target, known, use\)/);
});

test('a key for several uses may be bound to what fits one of them', () => {
  const ids = (l) => l.map((x) => x.id);
  assert.deepEqual(ids(bindables(dir, { type: 'any', uses: ['rdp', 'uac'] })), ['s-win-rdp', 's-win-nordp', 's-lin-gui']); // RDP or the Assistant
  assert.equal(bindables(dir, { type: 'any', uses: ['rdp', 'web'] }).length, 4); // with the web: every server, as "any"
  assert.equal(bindables(dir, { type: 'any', uses: ['uac', 'web'] }).length, 4);
});

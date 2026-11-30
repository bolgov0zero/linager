// Run with: node --test src/lib/keys/live.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { decodeLive, encodeLive } from './live.ts';
import { blankEntry, cleanEntry } from './vault.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the open vault goes to the other windows and comes back whole, and what is not a record is refused', () => {
  const e = { ...blankEntry(), id: 'a1', name: 'Home', login: 'me', password: 'pw' };
  const session = { key: new Uint8Array(32).fill(7), salt: new Uint8Array(16).fill(3), params: { m: 65536, t: 3, p: 1 } };
  const wire = JSON.parse(JSON.stringify(encodeLive({ rev: 5, at: 9, file: 'k.lvault', sum: 's', session, entries: [e] })));
  const back = decodeLive(wire, cleanEntry);
  assert.ok(back);
  assert.equal(back.rev, 5);
  assert.equal(back.file, 'k.lvault');
  assert.deepEqual([...back.session.key], [...session.key]);
  assert.deepEqual(back.session.params, session.params);
  assert.equal(back.entries[0].password, 'pw');
  assert.equal(decodeLive({}, cleanEntry), null, 'nothing is open');
  assert.equal(decodeLive({ ...wire, key: 'AAAA' }, cleanEntry), null, 'a key of the wrong size');
  assert.equal(decodeLive({ ...wire, entries: [{ nonsense: 1 }] }, cleanEntry), null);
});

test('the windows follow the vault: a new window opens it, a lock is a lock in all, the application keeps it in memory', () => {
  const s = read('./store.ts');
  assert.match(s, /export function closeVault\(\): void \{[\s\S]*native\.vaultLiveDelete\(\)/);
  assert.match(s, /if \(!rec\) \{\s*if \(here && liveSeen\) \{[\s\S]*closeLocal\(\);/, 'a lock elsewhere locks here');
  assert.match(s, /if \(!here \|\| rec\.rev > rev\) adopt\(rec\)/);
  assert.match(s, /closeLocal\(\);\s*session = opened\.session;/, 'opening here does not take the vault from the others first');
  const go = readFileSync(new URL('../../../../internal/local/vaultlive.go', import.meta.url), 'utf8');
  assert.ok(!/os\.WriteFile|os\.Create/.test(go), 'never written to the disk');
});

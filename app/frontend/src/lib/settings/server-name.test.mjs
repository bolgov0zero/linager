import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

// The name of the server is set in Settings, Connection (an administrator) and comes back to every client in /api/me.
test('Settings, Connection has the name of the server and talks to the identity calls', () => {
  const api = read('../api.ts');
  assert.match(api, /serverIdentity: \(\) => request<ServerIdentity>\('GET', 'api\/server\/identity'\)/);
  assert.match(api, /setServerName: \(name: string\) => request<ServerIdentity>\('PUT', 'api\/server\/name', \{ name \}\)/);
  assert.match(api, /server\?: ServerBrief/);
  const sec = read('./ConnectionSection.svelte');
  assert.match(sec, /api\.serverIdentity\(\)/);
  assert.match(sec, /api\.setServerName\(nameDraft\)/);
});

test('the texts of the name are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const d = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['st.conn.name.title', 'st.conn.name', 'st.conn.name.hint', 'st.conn.name.ph', 'st.conn.name.saved', 'st.conn.name.err', 'st.audit.action.connection.name']) {
      assert.ok(d[k], `${l}: ${k}`);
    }
  }
});

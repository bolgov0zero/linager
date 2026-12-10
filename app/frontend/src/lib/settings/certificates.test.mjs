import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { behind, moved, needsAttention, notReady } from './certificates-util.ts';

const agent = (name, over = {}) => ({ id: name, name, os: '', version: '1.21.0', online: true, ready: true, not_after: null, ca: 1, server_generation: 1, ...over });
const state = (generation, agents, ca = { generation: 1, previous: false }) => ({
  server: { generation, issued: '', not_after: '', fingerprint: '', fingerprint_alt: '' },
  ca: { issued: '', not_after: '', ...ca },
  min_version: '1.21.0', agents, clients: [{ id: 1, login: 'a', name: '', platform: 'ios', version: '1.20.5', ready: false, last_seen: '', server_generation: 1 }],
});

test('before the first replacement nobody is behind, an old version is not ready', () => {
  const s = state(1, [agent('a'), agent('old', { ready: false, server_generation: 0 })]);
  assert.equal(behind(s).agents.length, 0);
  assert.deepEqual(notReady(s).agents.map((a) => a.name), ['old']);
  assert.equal(notReady(s).clients.length, 1);
});

test('after a replacement those that have not connected since are behind', () => {
  const s = state(2, [agent('moved', { server_generation: 2 }), agent('away', { online: false })]);
  assert.deepEqual(behind(s).agents.map((a) => a.name), ['away']);
  assert.equal(moved(s, s.clients[0]), false);
  assert.equal(needsAttention(s, s.agents[0]), false);
  assert.equal(needsAttention(s, s.agents[1]), true);
});

test('a certificate of the replaced CA needs attention until the new one is there', () => {
  const s = state(1, [agent('new', { ca: 2 }), agent('old')], { generation: 2, previous: true });
  assert.deepEqual(s.agents.map((a) => needsAttention(s, a)), [false, true]);
});

test('every text of the page is there in both languages', () => {
  const source = readFileSync(new URL('./CertificatesSection.svelte', import.meta.url), 'utf8');
  const keys = [...source.matchAll(/t\('(st\.cert\.[a-zA-Z0-9_.]+)'/g)].map((m) => m[1]);
  assert.ok(keys.length > 30);
  for (const lang of ['ru', 'en']) {
    const d = JSON.parse(readFileSync(new URL(`../locales/${lang}.json`, import.meta.url), 'utf8'));
    for (const k of [...keys, 'st.settings.section.certificates', 'st.audit.action.cert.server.replace', 'st.audit.action.cert.ca.replace', 'st.audit.action.cert.ca.remove', 'st.audit.action.cert.agent.reissue']) {
      assert.ok(d[k], `${lang} ${k}`);
    }
  }
});

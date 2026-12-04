// Run with: node --test src/lib/settings/audit-view.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { auditGroupKey, auditKind, auditLines } from './audit-view.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('an action is a badge and a note under it', () => {
  assert.deepEqual(auditLines('Терминал/поток: открыт', 'Терминал и потоки'), { badge: 'Терминал/поток', note: 'открыт' });
  assert.deepEqual(auditLines('Удаление сервера', 'Серверы'), { badge: 'Серверы', note: 'Удаление сервера' });
  assert.deepEqual(auditLines('Вход', 'Вход'), { badge: 'Вход', note: '' });
  assert.deepEqual(auditLines('new.action', ''), { badge: 'new.action', note: '' });
});

test('the group and the badge of an action come from its key', () => {
  const groups = [{ value: '', key: 'all' }, { value: 'enroll.,server.', key: 'servers' }, { value: 'web.', key: 'web' }];
  assert.equal(auditGroupKey('server.delete', groups), 'servers');
  assert.equal(auditGroupKey('tag.create', groups), '');
  assert.deepEqual(auditKind('stream.open'), { icon: 'terminal', tone: 'term' });
  assert.deepEqual(auditKind('something.else'), { icon: 'info' });
});

test('every kind of a known action has an icon that exists, every kind of object a name in both languages', () => {
  const icons = read('../icons.ts');
  const known = [...read('./audit-actions.ts').split('KNOWN_ACTIONS')[1].split(']);')[0].matchAll(/'([a-z0-9_.]+)'/g)].map((m) => m[1]);
  for (const a of known) {
    const { icon } = auditKind(a);
    assert.notEqual(icon, 'info', a);
    assert.ok(icons.includes(`"${icon}":`), icon);
  }
  for (const l of ['ru', 'en']) {
    const d = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['server', 'user', 'web', 'system', 'enrollment', 'group', 'join_token', 'quicksupport', 'quicksupport_file', 'quicksupport_tag', 'snippet', 'tag', 'access', 'connection', 'device', 'dashboard']) assert.ok(d[`st.audit.target.${k}`], `${l} ${k}`);
  }
});

test('the journal scrolls on its own under a fixed head, and a record is two lines at most', () => {
  const s = read('./AuditSection.svelte');
  assert.match(s, /class="set-sec wide audit sp-fill"/);
  assert.match(s, /class="panel flush fill"/);
  const css = read('../../app.css');
  assert.match(css, /\.set-body:has\(>\.sp-fill\)\{display:flex;flex-direction:column;overflow:hidden\}/);
  assert.match(css, /\.aud \.l1,\.aud \.l2\{[^}]*white-space:nowrap/);
});

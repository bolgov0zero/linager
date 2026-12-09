// Run with: node --test src/lib/settings/warnings.test.mjs
// Settings, Warnings: which problems put a device among the "Problem" ones. The server decides; the page lists the kinds.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { sameSet, troubleOf, WARN_DEFAULT, WARN_GROUPS, WARN_KINDS, wouldCount } from './warnings-util.ts';

const read = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');
const card = (online, sample) => ({ id: 'a', name: 'a', address: '', os: 'Debian', agent_version: '1', online, last_seen_at: null, sample, spark: [], group_id: null });
const smp = (o = {}) => ({ cpu: 1, mem_pct: 1, disk_pct: 1, failed_services: 0, reboot_required: false, updates: 0, ...o });

test('the kinds are the ones the server knows, in its order, and the default is what the dashboard always counted', () => {
  const go = read('../../../../../server/warnings.go');
  const kinds = go.match(/var warnKinds = \[\]string\{([^}]*)\}/)[1].match(/"(\w+)"/g).map((x) => x.slice(1, -1));
  assert.deepEqual(WARN_KINDS.map((k) => k.id), kinds);
  const dflt = go.match(/var warnDefault = \[\]string\{([^}]*)\}/)[1].match(/"(\w+)"/g).map((x) => x.slice(1, -1));
  assert.deepEqual([...WARN_DEFAULT], dflt);
  assert.deepEqual(WARN_GROUPS.map((g) => WARN_KINDS.filter((k) => k.group === g).length > 0), [true, true, true]);
});

test('the limits are those of the server', () => {
  const go = read('../../../../../server/warnings.go');
  const num = (name) => Number(go.match(new RegExp(`${name}\\s*=\\s*([0-9.]+)`))[1]);
  assert.equal(num('warnCPU'), 75);
  assert.equal(num('warnMem'), 85);
  assert.equal(num('warnDisk'), 80);
  assert.equal(num('warnUpdates'), 10);
  assert.equal(num('warnImages'), 5);
  // strictly above for the percentages, from for the counts
  assert.deepEqual(troubleOf(card(true, smp({ cpu: 75, mem_pct: 85, disk_pct: 80, updates: 9 })), null), []);
  assert.deepEqual(troubleOf(card(true, smp({ cpu: 76, mem_pct: 86, disk_pct: 81, updates: 10, failed_services: 1, reboot_required: true, image_updates: 5 })), null), ['cpu', 'mem', 'disk', 'svc', 'reboot', 'upd', 'img']);
});

test('an offline device has only the trouble of being offline, an agent counts when a newer one is out', () => {
  assert.deepEqual(troubleOf(card(false, smp({ cpu: 99 })), null), ['off']);
  assert.deepEqual(troubleOf(card(true, smp()), 'unsupported'), ['agent']);
  assert.deepEqual(troubleOf(card(true, smp()), 'current'), []);
  assert.deepEqual(troubleOf(card(true, null), null), []);
  assert.deepEqual(troubleOf(card(true, smp({ image_updates: -1 })), null), []);
});

test('a choice counts a device only when it has a trouble that was chosen', () => {
  const sick = card(true, smp({ cpu: 99, updates: 20 }));
  assert.equal(wouldCount(sick, null, new Set(['disk'])), false);
  assert.equal(wouldCount(sick, null, new Set(['disk', 'upd'])), true);
  assert.equal(wouldCount(sick, null, new Set()), false);
  assert.ok(sameSet(new Set(['a', 'b']), new Set(['b', 'a'])));
  assert.ok(!sameSet(new Set(['a']), new Set(['a', 'b'])));
});

test('the page is a section of the settings of an administrator, after the metrics', () => {
  const sections = read('./sections.ts');
  assert.match(sections, /\{ id: 'metrics', icon: 'chart-line', admin: true \},\s*\{ id: 'warnings', icon: 'triangle-alert', admin: true \}/);
  const win = read('../win/SettingsWindow.svelte');
  assert.match(win, /current === 'warnings'\}<WarningsSection onauthlost/);
  const page = read('./WarningsSection.svelte');
  assert.match(page, /role="checkbox" aria-checked=\{chosen\.has\(k\.id\)\}/);
  assert.match(page, /api\.setWarnings\(/);
  assert.match(read('../api.ts'), /setWarnings: \(kinds: string\[\]\) => request<WarningsState>\('PUT', 'api\/warnings', \{ kinds \}\)/);
});

test('the dashboard, the totals and the Console follow the list of the server', () => {
  const status = read('../status.ts');
  assert.match(status, /export const isProblem = \(c: ServerCard\): boolean => \(c\.problems !== undefined \? c\.problems\.length > 0 : c\.online && levelOf\(c\) !== 'ok'\)/);
  assert.match(status, /if \(c\.problems !== undefined \? c\.problems\.length > 0 : lv !== 'ok'\) t\.problems\+\+;/);
  const dash = read('../Dashboard.svelte');
  assert.match(dash, /bad: cards\.filter\(isProblem\)\.length/);
  assert.match(dash, /filter === 'bad' && !isProblem\(c\)/);
});

test('the texts of the page are in both languages, with the audit action and its group', () => {
  const ru = JSON.parse(read('../locales/ru.json'));
  const en = JSON.parse(read('../locales/en.json'));
  const keys = ['st.settings.section.warnings', 'st.warn.lead', 'st.warn.scope', 'st.warn.head', 'st.warn.all', 'st.warn.none', 'st.warn.g.res', 'st.warn.g.sys', 'st.warn.g.more',
    'st.warn.sum', 'st.warn.of', 'st.warn.nobody', 'st.warn.saved', 'st.audit.action.warnings.settings', 'st.audit.group.warnings'];
  for (const k of WARN_KINDS) keys.push(`st.warn.k.${k.id}`, `st.warn.k.${k.id}.hint`);
  for (const k of keys) {
    assert.ok(ru[k], `ru ${k}`);
    assert.ok(en[k], `en ${k}`);
  }
  assert.match(read('./audit-actions.ts'), /'warnings\.settings'/);
});

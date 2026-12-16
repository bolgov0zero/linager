// Run with: node --test src/lib/console/quicksupport.test.mjs
// Quick Support in the application: its computers stand on top of the mode "Assistant", their tabs are not kept between starts,
// the files and the terminal open only when the person allowed the connection, and the right of an operator is not lost when the
// modules are edited.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the group of Quick Support is the first of the list, in the Assistant and the favourites, by the name of the computer', () => {
  const c = read('./Console.svelte');
  assert.match(c, /const qsOnTop = \$derived\(con\.mode === 'asst' \|\| con\.mode === 'fav' \? qsShown : \[\]\)/);
  assert.match(c, /mark=\{con\.mode === 'fav'\}/);
  assert.ok(c.indexOf('{#if qsOnTop.length > 0}') < c.indexOf('{#each entries as e'), 'above the folders');
  assert.match(read('../quicksupport/store.svelte.ts'), /a\.name\.localeCompare\(b\.name/);
  const row = read('../quicksupport/QSRow.svelte');
  assert.match(row, /<TagBadges tags=\{computer\.tags\}/);
});

test('a tab of Quick Support is not saved and closes with its computer', () => {
  const s = read('./store.svelte.ts');
  assert.match(s, /tabs: con\.tabs\.filter\(\(x\) => !x\.qs\)/);
  assert.match(s, /export function dropGoneQS\(/);
});

test('the terminal and the files of Quick Support are there only with the switch of the person, and are asked for', () => {
  const pane = read('../assistant/AssistantPane.svelte');
  // the server group of a computer of Quick Support exists only with a session that may be controlled
  assert.match(pane, /if \(quickSupport\) \{\s*if \(!live \|\| watching\) return \[\];/);
  assert.match(pane, /\{#if pc\?\.files_terminal\}/);
  assert.match(pane, /if \(!\(await callAt\(serverId, \(dev\) => qsApi\.access\(dev\)\)\)\.allowed\) \{[^}]*return;/);
  assert.doesNotMatch(pane, /\{#if quickSupport\}<button[^\n]*native\.openWindow\('terminal'/);
});

test('over a full screen the window of the terminal or the files opens only while that screen is in focus', () => {
  const pane = read('../assistant/AssistantPane.svelte');
  assert.match(pane, /native\.fullscreenGet\(\)[\s\S]*qsApi\.access\(dev\)[\s\S]*if \(overFullScreen\) await focused\(\);\s*if \(!gone\) await native\.openWindow\(what/);
});

test('moving the Assistant to a window is told apart from closing it', () => {
  assert.match(read('../assistant/AssistantPane.svelte'), /screen\?\.handOver\(\); onwindow\(\);/);
  assert.match(read('../assistant/AssistantSession.svelte'), /ws\.close\(moving \? ASSIST_MOVED_CODE : 1000\)/);
  assert.match(read('../assistant/protocol.ts'), /ASSIST_MOVED_CODE = 4032/);
});

test('a lost connection to a Quick Support computer comes back by itself with the mark of its window', () => {
  const session = read('../assistant/AssistantSession.svelte');
  assert.match(session, /const resume = crypto\.randomUUID\(\)/);
  assert.match(session, /assistantSocketUrl\(dev, session, watch, resume, canDecodeVp9\(\)\)/);
  assert.match(session, /beating && ev\.code !== 1000/);
  assert.match(session, /ws\.close\(ASSIST_LOST_CODE\)/);
  const protocol = read('../assistant/protocol.ts');
  assert.match(protocol, /RESUME_MS = 10_000/);
  assert.match(protocol, /MSG_BEAT = 10;/);
});

test('a computer of Quick Support has no list of sessions, no Ctrl+Alt+Del and no buttons of services', () => {
  const pane = read('../assistant/AssistantPane.svelte');
  assert.match(pane, /if \(quickSupport\) return;/);
  assert.match(pane, /\{#if online && !quickSupport\}<button[^\n]*sessionItems/);
  assert.match(pane, /linux \|\| quickSupport \? \[\] : \[\{ key: 'cad'/);
  assert.match(read('../server/ServicesTab.svelte'), /canAct = \$derived\(!s\.quick_support && hasModule\('services'\)\)/);
});

test('the right of Quick Support has a step of its own beside the modules', () => {
  const model = read('../settings/access-model.ts');
  assert.match(model, /modules: \(a\?\.modules \?\? \[\]\)\.filter\(\(m\) => m !== QS\)/);
  assert.match(model, /\[\.\.\.effectiveModules\(d\), \.\.\.\(d\.qs \? \[QS\] : \[\]\)\]/);
  assert.match(read('../settings/AccessWizard.svelte'), /step === 'qs'/);
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['st.settings.section.quicksupport', 'qs.waiting', 'qs.files.revokeText', 'qs.access.warn']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('a revoked file can be deleted, and every file has its log', () => {
  const section = read('../settings/QuickSupportSection.svelte');
  assert.match(section, /qsApi\.fileDelete\(f\.id\)/);
  assert.match(section, /<QSLogModal file=\{logOf\}/);
  assert.match(read('../settings/QSLogModal.svelte'), /qsApi\.fileLog\(file\.id\)/);
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['qs.files.delete', 'qs.files.antivirus', 'qs.log.open', 'qs.files.asking']) assert.ok(j[k], `${l} ${k}`);
    for (const k of ['qs.elevated', 'qs.limited', 'qs.switching']) assert.equal(j[k], undefined, `${l} ${k}`);
  }
});

test('the mark of Quick Support stands inside its button and blinks until the list was looked at', () => {
  const rail = read('./Console.svelte');
  assert.match(rail, /class:qs-pulse=\{marked && con\.mode !== 'asst' && unseenQS\(\)\}/);
  assert.match(rail, /markQSSeen\(\)/);
  assert.match(read('../Shell.svelte'), /class:qs-pulse=\{qsMark && unseenQS\(\)\}/);
  const css = read('../../app.css');
  assert.match(css, /\.qs-badge\{position:absolute;top:1px;right:1px/);
  assert.match(css, /@keyframes qs-pulse\{[^@]*inset/);
});

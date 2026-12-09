import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');

test('a Mac has a mark of its own, files that start in /Users and its own filter in the Console', () => {
  const status = read('../status.ts');
  assert.match(status, /isMacOs = \(os: string\): boolean => os\.startsWith\('macOS'\)/);
  assert.match(status, /isMacOs\(os\) \? '\/Users' : '\/root'/);
  const filter = read('./filter.ts');
  assert.match(filter, /osOf = \(windows: boolean, mac: boolean\): FilterOs => \(windows \? 'windows' : mac \? 'macos' : 'linux'\)/);
  assert.match(filter, /type FilterOs = 'linux' \| 'windows' \| 'macos'/);
});

test('the updates of a Mac are listed only', () => {
  const tab = read('../server/mac/MacUpdatesTab.svelte');
  assert.match(tab, /'macupdate', 'list'/);
  assert.doesNotMatch(tab, /openStream/);
  assert.match(read('../me.svelte.ts'), /includes\('macupdate'\)/);
});

test('the Assistant of a Mac keeps Command as Command and offers no keys of Windows', () => {
  const session = read('../assistant/AssistantSession.svelte');
  assert.match(session, /toMac = \(\): boolean => info\?\.platform === 'mac'/);
  assert.match(session, /isMac && !toMac\(\) && isMeta\(e\.code\)/);
  assert.match(session, /hello\.no_input/);
  const pane = read('../assistant/AssistantPane.svelte');
  assert.match(pane, /\['MetaLeft', 'Space'\]/);
  assert.match(pane, /!linux && !mac && !watching && !quickSupport/);
});

test('every language has the strings of a Mac', () => {
  for (const lang of ['ru', 'en']) {
    const m = JSON.parse(read(`../locales/${lang}.json`));
    for (const k of ['asv.link.runMac', 'asv.link.macHint', 'pult.filter.os.macos', 'mup.byHand', 'mup.checking', 'assist.spotlight', 'assist.noInput']) assert.ok(m[k], `${lang} ${k}`);
  }
});

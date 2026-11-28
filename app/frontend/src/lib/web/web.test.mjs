// Run with: node --test src/lib/web/web.test.mjs
// The web resources: the pack of the icons is the one the server accepts, every text that the sources use exists in both languages,
// the settings of a server have the sections of the mockup, and the tab frees its proxy when it closes.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const ru = JSON.parse(read('../locales/ru.json'));
const en = JSON.parse(read('../locales/en.json'));

test('the icons of the pack are the ones the server accepts', () => {
  const ts = [...read('./web.ts').match(/WEB_ICONS = \[([\s\S]*?)\] as const/)[1].matchAll(/'([a-z-]+)'/g)].map((m) => m[1]);
  const go = [...read('../../../../../server/api_web.go').match(/var webIcons = \[\]string\{([\s\S]*?)\}/)[1].matchAll(/"([a-z-]+)"/g)].map((m) => m[1]);
  assert.equal(ts.length, 24);
  assert.deepEqual(ts, go);
});

test('every text the web sources use exists in Russian and English', () => {
  const files = ['./WebSection.svelte', './WebForm.svelte', './WebPane.svelte', './web.ts', '../console/Console.svelte', '../server/ServerSettingsModal.svelte'];
  const missing = [];
  for (const f of files) {
    for (const m of read(f).matchAll(/\bt\(\s*[`']((?:web|ssm)\.[\w.${}]+)[`']/g)) {
      const keys = m[1].includes('${') ? expand(m[1]) : [m[1]];
      for (const k of keys) for (const [l, d] of [['ru', ru], ['en', en]]) if (!d[k]) missing.push(`${f} ${l} ${k}`);
    }
  }
  assert.deepEqual(missing, []);
});
// a key with a template part: the parts the sources can fill in
function expand(k) {
  if (k.startsWith('web.why.')) return ['proxy_denied', 'no_module', 'timeout', 'unreachable'].map((x) => `web.why.${x}`);
  if (k.startsWith('web.fail.')) return ['proxy_off', 'offline', 'down', 'gone', 'failed'].flatMap((x) => [`web.fail.${x}.title`, `web.fail.${x}.text`]);
  if (k.startsWith('ssm.sec.')) return ['tags', 'autorun', 'tray', 'proxy'].map((x) => `ssm.sec.${x}`);
  throw new Error(`unknown template key ${k}`);
}

test('the languages have the same web keys', () => {
  const keys = (d) => Object.keys(d).filter((k) => /^(web|ssm\.proxy|ssm\.sec)\./.test(k)).sort();
  assert.deepEqual(keys(ru), keys(en));
  assert.ok(keys(ru).length > 80);
});

test('the settings of a server have the sections Tags, Autorun, Tray and Intermediary, and the intermediary only for Linux', () => {
  const m = read('../server/ServerSettingsModal.svelte');
  const ids = [...m.match(/const SECTIONS[\s\S]*?\];/)[0].matchAll(/id: '(\w+)'/g)].map((x) => x[1]);
  assert.deepEqual(ids, ['tags', 'autorun', 'tray', 'proxy']);
  assert.match(m, /\.\.\.\(server\.linux \? \[\{ id: 'proxy' as const/);
  assert.match(m, /api\.setProxy\(server\.id, proxyOn, limit \? allow : ''\)/); // without the switch "limit" the list is cleared
  assert.match(m, /let limit = \$state\(server\.proxy\.allow\.trim\(\) !== ''\)/); // the list is optional: off when there is none
});

test('the tab of a resource stops its proxy when it closes, and opens it through the server first', () => {
  const p = read('./WebPane.svelte');
  assert.match(p, /onDestroy\(\(\) => \{[\s\S]*native\.webClose\(resId\)/);
  assert.match(p, /api\.webOpen\(resId\)[\s\S]*api\.webCheckOne\(resId\)[\s\S]*native\.webOpen\(resId, cur\.address, reload\)/);
  assert.match(p, /referrerpolicy="no-referrer"/); // the address of the application has a secret in it
  assert.match(p, /aria-label=\{t\('web\.refresh'\)\}/);
});

test('the section Web is the third section of the top bar, and an operator gets no buttons to change', () => {
  assert.match(read('../Shell.svelte'), /setSection\('web'\)[\s\S]*name="globe"[\s\S]*t\('nav\.web'\)/);
  const s = read('./WebSection.svelte');
  assert.match(s, /\{#if admin\}<button class="btn primary"[^>]*>[^<]*<Icon name="plus"/);
  assert.match(s, /\{#if admin\}<span class="ra">/);
  assert.match(read('../console/Console.svelte'), /if \(isAdmin\(\)\) \{\s*items\.push\(\{ key: 'edit'/);
});

test('the Console keeps the web tabs: one tab per resource, and a favourite is a resource', () => {
  const st = read('../console/store.svelte.ts');
  assert.match(st, /export function openWebTab/);
  assert.match(st, /x\.mode === 'web' && x\.resId === resId/);
  assert.match(read('../console/Console.svelte'), /api\.webFavorite\(r\.id, !r\.favorite\)/);
  assert.ok(readdirSync(new URL('.', import.meta.url)).includes('WebPane.svelte'));
});

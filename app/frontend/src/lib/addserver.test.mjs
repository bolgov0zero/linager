// Run with: node --test src/lib/addserver.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { fmtClock } from './addserver/clock.ts';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');
const ru = JSON.parse(src('./locales/ru.json'));
const en = JSON.parse(src('./locales/en.json'));

test('the clock of a new link runs by the second and gives way to words from a day on', () => {
  assert.equal(fmtClock(3599.9), '59:59');
  assert.equal(fmtClock(5), '0:05');
  assert.equal(fmtClock(18719), '5:11:59');
  assert.equal(fmtClock(-3), '0:00');
  assert.equal(fmtClock(86400), null);
});

test('the command of the first way is shown in a box with a copy button, and each of the two ways has its own copy button', () => {
  const link = src('./addserver/LinkTab.svelte');
  const markup = link.slice(link.indexOf('</script>'));
  assert.match(markup, /class="asv-cmd"/);
  assert.doesNotMatch(markup, /<pre|\.token/);
  assert.match(link, /kind: 'external'/);
  assert.match(link, /kind: 'local'/);
  assert.match(link, /writeText\(cmd\.command\)/);
});

test('every text of "Add server" is there in both languages', () => {
  const keys = (d) => Object.keys(d).filter((k) => k.startsWith('asv.')).sort();
  assert.deepEqual(keys(ru), keys(en));
  for (const f of readdirSync(new URL('./addserver/', import.meta.url))) {
    for (const [, key] of src(`./addserver/${f}`).matchAll(/'(asv\.[A-Za-z0-9_.]+)'/g)) assert.ok(ru[key] !== undefined, `${f}: ${key}`);
  }
});

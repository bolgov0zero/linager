// The switch must show a change made at once by whoever it asks: a cancelled click would put the old position back over it.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

test('the switch does not cancel its click; it puts the position back by hand and asks', () => {
  const s = readFileSync(new URL('./Switch.svelte', import.meta.url), 'utf8');
  assert.doesNotMatch(s, /onclick=[^>]*preventDefault/);
  assert.match(s, /onchange=\{\(e\) => \{ e\.currentTarget\.checked = checked; onflip\(\); \}\}/);
});

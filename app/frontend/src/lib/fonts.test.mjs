import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import test from 'node:test';

// The stylesheet is built into assets/: an address written relative to src/ is left as it is by the build and points at
// assets/fonts, which does not exist. An address from the root of public/ is rewritten to the right relative one.
test('every file the stylesheet asks for is addressed from public/ and is there', () => {
  const css = readFileSync(new URL('../app.css', import.meta.url), 'utf8');
  const urls = [...css.matchAll(/url\((["']?)([^)"']+)\1\)/g)].map((m) => m[2]).filter((u) => !u.startsWith('data:'));
  assert.ok(urls.length >= 5, 'the fonts of the application');
  for (const u of urls) {
    assert.ok(u.startsWith('/'), u);
    assert.ok(existsSync(new URL(`../../public${u}`, import.meta.url)), u);
  }
});

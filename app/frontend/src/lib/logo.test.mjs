// Run with: node --test src/lib/logo.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');

test('the pixel logo is drawn at a multiple of its grid, so every square of it is the same', () => {
  const svg = src('../../public/icon.svg');
  const grid = Number(/viewBox="0 0 (\d+) \1"/.exec(svg)[1]);
  const [, w, h] = /^\.logo\{width:(\d+)px;height:(\d+)px/m.exec(src('../app.css'));
  assert.equal(w, h);
  assert.equal(Number(w) % grid, 0, `${w} px is not a multiple of ${grid}`);
  // the same mark as the launcher and the iPhone are made from
  assert.equal(svg, src('../../../../web/public/icon.svg'));
});

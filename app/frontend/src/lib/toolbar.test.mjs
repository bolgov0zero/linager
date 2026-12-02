// Run with: node --test src/lib/toolbar.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');

test('everything in the bar of the dashboard is as high as its small buttons', () => {
  const css = src('../app.css');
  assert.match(css, /\.toolbar \.field\{height:var\(--btn-sm\)\}/);
  assert.match(css, /\.toolbar \.seg\{height:var\(--btn-sm\)\}\.toolbar \.seg button\{height:100%\}/);
  assert.match(css, /\.btn\.sm\{height:var\(--btn-sm\)/);
  assert.match(css, /\.chip\{display:inline-flex;align-items:center;height:26px/);
  assert.match(css, /--btn-sm:26px/);
});

// Run with: node --test src/lib/web/zoom.test.mjs
// The steps of the zoom of a page: they walk the list, stop at its ends and work from a value that is not on it.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = readFileSync(new URL('./web.ts', import.meta.url), 'utf8');
const body = src.match(/export const ZOOMS[\s\S]*?\nexport function zoomStep[\s\S]*?\n}\n/)[0].replace(/export /g, '').replace(/ as const/, '').replace(/\(cur: number, dir: 1 \| -1\): number/, '(cur, dir)');
const { zoomStep, ZOOMS } = new Function(`${body}; return { zoomStep, ZOOMS };`)();

test('the steps of the zoom', () => {
  assert.equal(zoomStep(1, 1), 1.1);
  assert.equal(zoomStep(1, -1), 0.9);
  assert.equal(zoomStep(2, 1), 2);
  assert.equal(zoomStep(0.5, -1), 0.5);
  assert.equal(zoomStep(1.2, 1), 1.25);
  assert.equal(zoomStep(1.2, -1), 1.1);
  assert.equal(ZOOMS.includes(1), true);
});

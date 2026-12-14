// Run with: node --test src/lib/terminal-fit.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { candidates, pickFont } from './terminal-fit.ts';

// the heights of a row that the web view gave for the sizes of the text (steps of a whole pixel)
const cell = (size) => (size < 12.4 ? 14 : size < 13.6 ? 15 : 16);

test('the sizes tried are the usual one and a few percent either way', () => {
  const c = candidates(13);
  assert.equal(c[0], 13);
  assert.ok(Math.min(...c) >= 13 * 0.95 - 0.01 && Math.max(...c) <= 13 * 1.05 + 0.01);
  assert.equal(new Set(c).size, c.length);
});

test('the size that fills the height with whole rows wins', () => {
  // 400 = 25 rows of 16, while 15 leaves 10
  const size = pickFont(13, 400, cell);
  assert.equal(cell(size), 16);
  assert.equal(400 % cell(size), 0);
});

test('when the usual size already fits, it stays', () => {
  assert.equal(pickFont(13, 390, cell), 13); // 26 rows of 15
});

test('of equal leftovers the size nearest to the usual one is chosen', () => {
  const flat = () => 15;
  assert.equal(pickFont(13, 407, flat), 13);
});

test('no height or no measure: the usual size', () => {
  assert.equal(pickFont(13, 0, cell), 13);
  assert.equal(pickFont(13, 400, () => 0), 13);
});

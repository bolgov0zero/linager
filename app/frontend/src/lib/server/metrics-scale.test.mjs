// Run with: node --test src/lib/server/metrics-scale.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { niceTop } from './metrics-scale.ts';

test('the top is a round number not below the value', () => {
  assert.equal(niceTop(1), 1);
  assert.equal(niceTop(1.2), 2);
  assert.equal(niceTop(2), 2);
  assert.equal(niceTop(3), 5);
  assert.equal(niceTop(7), 10);
  assert.equal(niceTop(731_000), 1_000_000);
  assert.equal(niceTop(2_300_000), 5_000_000);
  assert.equal(niceTop(100), 100);
});

test('nothing to measure gives a scale of 1', () => {
  assert.equal(niceTop(0), 1);
  assert.equal(niceTop(-3), 1);
  assert.equal(niceTop(NaN), 1);
});

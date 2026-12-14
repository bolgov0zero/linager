// Run with: node --test src/lib/live-cards.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { applyMetrics, SPARK_LEN } from './live-cards.ts';

const card = (id, cpu = 1, ts = 10) => ({ id, name: id, sample: { ts, cpu }, spark: Array.from({ length: SPARK_LEN }, (_, i) => i) });

test('a measurement goes into the card of its server and the small chart moves on', () => {
  const cards = [card('a'), card('b')];
  assert.equal(applyMetrics(cards, { server_id: 'b', sample: { ts: 15, cpu: 77 } }), true);
  assert.equal(cards[1].sample.cpu, 77);
  assert.equal(cards[1].spark.length, SPARK_LEN);
  assert.equal(cards[1].spark.at(-1), 77);
  assert.equal(cards[1].spark[0], 1);
  assert.equal(cards[0].sample.cpu, 1);
});

test('a card that has no measurement yet takes the first one', () => {
  const cards = [{ id: 'a', sample: null, spark: [] }];
  assert.equal(applyMetrics(cards, { server_id: 'a', sample: { ts: 5, cpu: 3 } }), true);
  assert.deepEqual(cards[0].spark, [3]);
});

test('an older measurement does not replace a newer one', () => {
  const cards = [card('a', 50, 100)];
  assert.equal(applyMetrics(cards, { server_id: 'a', sample: { ts: 90, cpu: 9 } }), true);
  assert.equal(cards[0].sample.cpu, 50);
});

test('what is not a measurement of a known server is left alone', () => {
  const cards = [card('a')];
  assert.equal(applyMetrics(cards, undefined), false);
  assert.equal(applyMetrics(cards, {}), false);
  assert.equal(applyMetrics(cards, { server_id: 'zzz', sample: { ts: 1, cpu: 1 } }), false);
  assert.equal(applyMetrics(cards, { server_id: 'a', sample: { ts: 1 } }), false);
});

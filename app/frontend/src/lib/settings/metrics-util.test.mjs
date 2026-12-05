import { test } from 'node:test';
import assert from 'node:assert/strict';
import { PERIODS, PRESETS, forecast, layerFor, presetOf, problems } from './metrics-util.ts';

const limits = { '1m': { min: 1, max: 90 }, '5m': { min: 7, max: 365 }, '15m': { min: 30, max: 730 }, '1h': { min: 30, max: 1825 } };

test('a shorter retention reads coarser layers and hides what cannot be filled', () => {
  const read = (days) => PERIODS.map((p) => layerFor(p, days));
  assert.deepEqual(read(PRESETS.std), [-1, 0, 0, 1, 1, 2, 3]);
  assert.deepEqual(read(PRESETS.eco), [-1, 0, 1, 2, 3, null, null]);
});

test('the presets are valid and the mistakes are named', () => {
  for (const [name, days] of Object.entries(PRESETS)) {
    assert.deepEqual(problems(days, limits), [], name);
    assert.equal(presetOf(days), name);
  }
  assert.equal(presetOf([7, 90, 180, 361]), 'own');
  assert.deepEqual(problems([0, 90, 180, 360], limits), [{ index: 0, kind: 'range' }]);
  assert.deepEqual(problems([30, 14, 180, 360], limits), [{ index: 1, kind: 'order' }]);
  assert.deepEqual(problems([7, NaN, 180, 360], limits).map((p) => p.kind), ['range']);
});

test('the forecast adds half a partition to every layer', () => {
  const tiers = [{ id: '1m', bytes: 0, bytes_per_day: 100, partition_days: 1 }, { id: '5m', bytes: 0, bytes_per_day: 10, partition_days: 7 }];
  assert.equal(forecast(tiers, [2, 14, 30, 90]), 100 * 2.5 + 10 * 17.5);
});

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { endWin, feedWin, newWinRun } from './win-updates.ts';

const log = 'Found 2 update(s).\r\n  Cumulative Update (KB5037771)\r\n  Defender definition update\r\nDownloading...\r\n'
  + 'Download finished (code 2).\r\nInstalling...\r\n'
  + '  Cumulative Update (KB5037771) -> result 2 (0)\r\n  Defender definition update -> result 4 (80240022)\r\n'
  + 'Installation finished (code 3).\r\nA restart is required.\r\n';

test('every update gets its own state, wherever the text is cut', () => {
  for (const size of [1, 7, 50, log.length]) {
    const run = newWinRun();
    for (let i = 0; i < log.length; i += size) feedWin(run, log.slice(i, i + size));
    assert.deepEqual(run.states, { 'Cumulative Update (KB5037771)': 'done', 'Defender definition update': 'error' }, `pieces of ${size}`);
    assert.deepEqual(run.messages, { 'Defender definition update': '4 (80240022)' });
    assert.equal(run.stage, 'setup');
    assert.equal(run.failure, '');
  }
});

test('the phases, and what the log never settles', () => {
  const run = newWinRun();
  feedWin(run, 'Found 1 update(s).\n  U\n');
  assert.deepEqual(run.states, { U: 'queued' });
  feedWin(run, 'Downloading...\n');
  assert.equal(run.states.U, 'running');
  assert.equal(run.stage, 'download');
  feedWin(run, 'Download finished (code 4).\nNothing was downloaded.\n');
  endWin(run);
  assert.equal(run.states.U, 'skipped');
  assert.equal(run.failure, 'Nothing was downloaded.');
});

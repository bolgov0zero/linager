// Run with: node --test src/lib/terminal-clip.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { OSC52_MAX, forcesSelection, osc52Text } from './terminal-clip.ts';

const b64 = (s) => Buffer.from(s, 'utf8').toString('base64');

test('OSC 52 gives the text to copy, in UTF-8', () => {
  assert.equal(osc52Text(`c;${b64('привет\nworld')}`), 'привет\nworld');
  assert.equal(osc52Text(`;${b64('x')}`), 'x');
});

test('OSC 52 never reads the clipboard and takes no broken or huge data', () => {
  for (const data of ['c;?', 'c;', 'c', '', 'c;***', `c;${'A'.repeat(Math.ceil(OSC52_MAX / 3) * 4 + 4)}`]) assert.equal(osc52Text(data), null, data.slice(0, 20));
});

test('a selection against the program is made with Option on a Mac and Shift elsewhere, by the left button', () => {
  const e = (o) => ({ button: 0, altKey: false, shiftKey: false, ...o });
  assert.equal(forcesSelection(e({ altKey: true }), true), true);
  assert.equal(forcesSelection(e({ shiftKey: true }), true), false);
  assert.equal(forcesSelection(e({ shiftKey: true }), false), true);
  assert.equal(forcesSelection(e({ altKey: true }), false), false);
  assert.equal(forcesSelection(e({ altKey: true, button: 2 }), true), false);
});

test('the terminal is set up for it, and only the one the person is in takes the clipboard from the server', () => {
  const s = readFileSync(new URL('./TerminalPane.svelte', import.meta.url), 'utf8');
  assert.match(s, /macOptionClickForcesSelection: true/);
  assert.match(s, /term\.parser\.registerOscHandler\(52,/);
  assert.match(s, /text !== null && document\.hasFocus\(\) && el\.contains\(document\.activeElement\)/);
  assert.match(s, /term\.modes\.mouseTrackingMode !== 'none' && forcesSelection\(e, mac\)/);
});

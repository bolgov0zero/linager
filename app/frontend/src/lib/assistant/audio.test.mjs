import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { unpackAudio, waveOf } from './audio.ts';

// the block and the samples the Go encoder and decoder made (internal/assist/testdata/audio.json): the viewer decodes the same numbers
const fixture = JSON.parse(readFileSync(new URL('../../../../../internal/assist/testdata/audio.json', import.meta.url), 'utf8'));

test('a block decodes to the samples the computer side decodes to', () => {
  const block = Uint8Array.from(Buffer.from(fixture.block, 'base64'));
  const got = unpackAudio(block);
  assert.ok(got);
  assert.equal(got.rate, fixture.rate);
  assert.deepEqual(Array.from(got.samples), fixture.samples);
});

test('a block that is not known is refused', () => {
  const block = Uint8Array.from(Buffer.from(fixture.block, 'base64'));
  assert.equal(unpackAudio(block.subarray(0, 4)), null);
  assert.equal(unpackAudio(Uint8Array.of(9, ...block.subarray(1))), null);
  assert.equal(unpackAudio(Uint8Array.of(1, 2, ...block.subarray(2))), null);
  assert.equal(unpackAudio(new Uint8Array(0)), null);
});

test('a wave message of the remote desktop gives its samples, the other messages give nothing', () => {
  const data = Uint8Array.of(0x01, 0x00, 0xff, 0xff, 0x00, 0x80, 0xff, 0x7f); // 1, -1, -32768, 32767
  const got = waveOf({ type: 'wave', sampleRate: 44100, channels: 2, data });
  assert.ok(got);
  assert.deepEqual(Array.from(got.samples), [1, -1, -32768, 32767]);
  assert.equal(got.rate, 44100);
  assert.equal(got.channels, 2);
  assert.equal(waveOf({ type: 'volume', left: 1, right: 1 }), null);
  assert.equal(waveOf({ type: 'close' }), null);
  assert.equal(waveOf({ type: 'wave', sampleRate: 44100, channels: 0, data }), null);
  assert.equal(waveOf({ type: 'wave', sampleRate: 5, channels: 2, data }), null);
  assert.equal(waveOf({ type: 'wave', sampleRate: 44100, channels: 2, data: 'x' }), null);
  assert.equal(waveOf(null), null);
});

// Run with: node --test src/lib/live.test.mjs
// One connection of events per page, however many parts of the interface listen: six streams would take every connection the web
// view has to the application, and the requests of every window would wait (the settings of Quick Support did not refresh).
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { subscribeLive } from './live.ts';

class FakeSource {
  static all = [];
  listeners = {};
  closed = false;
  constructor() {
    FakeSource.all.push(this);
  }
  addEventListener(type, fn) {
    (this.listeners[type] ??= []).push(fn);
  }
  emit(type) {
    for (const fn of this.listeners[type] ?? []) fn();
  }
  close() {
    this.closed = true;
  }
}
globalThis.EventSource = FakeSource;

test('many subscribers share one connection, each gets its events, and the last one closes it', () => {
  const got = [];
  const stops = [
    subscribeLive(() => got.push('a'), ['devices']),
    subscribeLive(() => got.push('b'), ['quicksupport']),
    subscribeLive(() => got.push('c')),
    subscribeLive(() => got.push('d'), ['quicksupport']),
  ];
  assert.equal(FakeSource.all.length, 1);
  const [s] = FakeSource.all;
  s.emit('quicksupport');
  assert.deepEqual(got, ['b', 'd']);
  got.length = 0;
  s.emit('metrics');
  s.emit('devices');
  assert.deepEqual(got, ['c', 'a']);
  stops[0]();
  stops[1]();
  stops[2]();
  assert.equal(s.closed, false);
  stops[3]();
  assert.equal(s.closed, true);
  const again = subscribeLive(() => {}, ['status']);
  assert.equal(FakeSource.all.length, 2);
  again();
});

test('nothing but live.ts opens a stream of events', () => {
  const walk = (dir) => readdirSync(dir, { withFileTypes: true }).flatMap((e) => (e.isDirectory() ? walk(new URL(`${e.name}/`, dir)) : [new URL(e.name, dir)]));
  const bad = walk(new URL('./', import.meta.url)).filter((u) => /\.(ts|svelte)$/.test(u.pathname) && !u.pathname.endsWith('/live.ts') && readFileSync(u, 'utf8').includes('new EventSource('));
  assert.deepEqual(bad.map(String), []);
});

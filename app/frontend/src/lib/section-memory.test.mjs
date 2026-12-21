import { test } from 'node:test';
import assert from 'node:assert/strict';
import { onSection, prefServer } from './section-memory.ts';

const web = { id: 'web-01', tab: 'updates' };

test('a server left for another section comes back with its tab', () => {
  const away = onSection('dash', 'console', web, null);
  assert.deepEqual(away, { show: 'list', left: web });
  const on = onSection('console', 'web', null, away.left);
  assert.deepEqual(on, { show: 'same', left: web });
  assert.deepEqual(onSection('web', 'dash', null, on.left), { show: web, left: web });
});

test('a second press on Servers goes to the list and forgets the server', () => {
  assert.deepEqual(onSection('dash', 'dash', web, null), { show: 'list', left: null });
  assert.deepEqual(onSection('console', 'dash', null, null), { show: 'same', left: null });
});

test('a server page opened from the Console stays when Servers is pressed', () => {
  assert.deepEqual(onSection('console', 'dash', web, null), { show: 'same', left: null });
});

test('the list of devices reads the choices of the server of the window, not of the device that was just left', () => {
  // the page of a device of "b" made "b" active; the window is on "a"
  assert.equal(prefServer('a', 'b'), 'a');
  // a window that knows no current server falls back to the active one
  assert.equal(prefServer('', 'b'), 'b');
});

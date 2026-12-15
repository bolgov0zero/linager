// Run with: node --test src/lib/signout.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');

test('a request that the server answers with 401 (or a refused device) while the application is open sends it to the sign-in screen', () => {
  const api = src('./api.ts');
  assert.match(api, /export function onAuthLost/);
  assert.match(api, /res\.status === 401 \|\| \(res\.status === 403 && code === 'device_denied'\)/);
  // the answers that are 401 on their own account are not a lost session
  assert.match(api, /path === 'api\/login' \|\| path === 'api\/me' \|\| path === 'api\/logout'/);
  const app = src('../App.svelte');
  assert.match(app, /function signedOut\(text: string\)/);
  assert.match(app, /stage = 'login'/);
  assert.match(app, /onAuthLost\(\(code, server\) => \{/);
  assert.match(app, /signedOut\(code === 'device_denied'/);
  // a server that is not on the screen only gets its state changed
  assert.match(app, /server !== getActiveServer\(\)\) return setServerState\(server, 'login'\)/);
});

test('a device that is removed or refused is told on the live stream and leaves at once', () => {
  const app = src('../App.svelte');
  assert.match(app, /subscribeLive\(\(\) => signedOut\(t\('login\.err\.deviceGone'\)\), \['signedout'\]\)/);
  assert.match(app, /if \(stage !== 'main' \|\| win\) return;/); // the windows of a server do not leave by themselves
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(src(`./locales/${l}.json`));
    for (const k of ['login.err.deviceGone', 'login.err.sessionEnded', 'login.err.deviceDenied']) assert.ok(j[k], `${l} ${k}`);
  }
});

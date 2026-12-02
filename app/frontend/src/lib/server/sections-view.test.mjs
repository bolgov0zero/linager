import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { firstAddress, mainAdapter } from './net-view.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the main connection of a Windows computer is the one that is up and has a gateway, a physical one first', () => {
  const a = (index, up, virtual, gateway) => ({ index, up, virtual, gateway });
  assert.equal(mainAdapter([a(1, true, true, '172.29.0.1'), a(2, true, false, '192.168.1.1')]).index, 2);
  assert.equal(mainAdapter([a(1, true, false, '0.0.0.0'), a(2, true, true, '10.0.0.1')]).index, 2);
  assert.equal(mainAdapter([a(1, false, false, ''), a(2, true, false, '')]).index, 2);
  assert.equal(mainAdapter([a(7, false, false, '')]).index, 7);
  assert.equal(mainAdapter([]), null);
  assert.deepEqual([firstAddress([]), firstAddress(['10.0.0.1/24']), firstAddress(['10.0.0.1/24', 'fe80::1/64'])], ['', '10.0.0.1/24', '10.0.0.1/24 +1']);
});

test('the dangerous actions of the new screens still ask first', () => {
  const docker = read('./DockerTab.svelte');
  assert.match(docker, /async function prune\(\)[\s\S]*confirmAsk\(\{ title: t\('docker\.prune\.title'\)[\s\S]*danger: true[\s\S]*dockerRemoveImage/);
  const sec = read('./SecurityTab.svelte');
  assert.match(sec, /async function end\([\s\S]*confirmAsk\([\s\S]*securityTerminate/);
  assert.match(sec, /async function removeKey\([\s\S]*confirmAsk\([\s\S]*securityKeyRemove/);
  // a rule is looked up by its text before it is replaced: the live rules are read again behind the dialog
  const fw = read('./FirewallTab.svelte');
  assert.match(fw, /rules\.findIndex\(\(r\) => r\.text === d\.original\)/);
  assert.match(fw, /firewallValidate\(sid, next\)[\s\S]*commit\(next\)/);
});

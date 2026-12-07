import { test } from 'node:test';
import assert from 'node:assert/strict';
import { actionsFor, canKeepMemory, matches, nameError, needsAsk } from './virt-util.ts';

test('the actions follow the state, the kind and the hypervisor', () => {
  assert.deepEqual(actionsFor('proxmox', 'running', 'vm'), ['shutdown', 'reboot', 'stop', 'reset']);
  assert.deepEqual(actionsFor('proxmox', 'running', 'lxc'), ['shutdown', 'reboot', 'stop']);
  assert.deepEqual(actionsFor('hyperv', 'running', 'vm'), ['shutdown', 'reboot', 'pause', 'save', 'stop', 'reset']);
  assert.deepEqual(actionsFor('proxmox', 'paused', 'vm'), ['resume', 'stop']);
  assert.deepEqual(actionsFor('proxmox', 'stopped', 'lxc'), ['start']);
  assert.deepEqual(actionsFor('proxmox', 'template', 'vm'), []);
  assert.deepEqual(['start', 'shutdown', 'reboot', 'stop', 'reset', 'resume'].filter(needsAsk), ['shutdown', 'reboot', 'stop', 'reset']);
});

test('names of snapshots, memory and the search', () => {
  const have = [{ id: 'before', name: 'before' }];
  assert.equal(nameError('proxmox', have, ''), 'virt.snap.err.empty');
  assert.equal(nameError('proxmox', have, '1 bad'), 'virt.snap.err.chars');
  assert.equal(nameError('proxmox', have, 'before'), 'virt.snap.err.taken');
  assert.equal(nameError('proxmox', have, 'current'), 'virt.snap.err.taken');
  assert.equal(nameError('proxmox', have, 'after-1'), '');
  assert.equal(nameError('hyperv', have, 'before Windows update'), '');
  assert.equal(canKeepMemory('proxmox', 'vm', 'running'), true);
  assert.equal(canKeepMemory('proxmox', 'lxc', 'running'), false);
  assert.equal(canKeepMemory('hyperv', 'vm', 'running'), false);
  const m = { id: '101', name: 'gitlab', kind: 'vm' };
  assert.equal(matches(m, 'proxmox', 'all', '10'), true);
  assert.equal(matches(m, 'hyperv', 'all', '10'), false);
  assert.equal(matches(m, 'proxmox', 'lxc', ''), false);
});

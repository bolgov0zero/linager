import { test } from 'node:test';
import assert from 'node:assert/strict';
import { actionsFor, canKeepMemory, isOpenAction, matches, memShares, nameError, needsAsk, share } from './virt-util.ts';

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

test('the memory of a host: the largest machines, the others together, the rest of what is in use', () => {
  const vm = (name, mem, state = 'running', node = 'h') => ({ name, mem, state, node });
  const machines = [vm('a', 1), vm('b', 8), vm('c', 2), vm('off', 4, 'stopped'), vm('elsewhere', 9, 'running', 'x'), vm('d', 3, 'paused')];
  const s = memShares(machines, { name: 'h', mem: 20 }, 2);
  assert.deepEqual(s.top.map((x) => x.name), ['b', 'd']);
  assert.deepEqual(s.more, { n: 2, bytes: 3 });
  assert.equal(s.system, 6);
  assert.equal(memShares(machines, { name: 'h', mem: 5 }).system, 0);
  assert.equal(share(1, 128), 0.8);
  assert.equal(share(5, 0), 0);
});

test('in the open: what is used every day, never what loses data', () => {
  assert.deepEqual(actionsFor('hyperv', 'running', 'vm').filter(isOpenAction), ['shutdown', 'reboot', 'pause']);
  assert.deepEqual(actionsFor('hyperv', 'paused', 'vm').filter(isOpenAction), ['resume']);
});

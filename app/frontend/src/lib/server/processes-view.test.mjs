import { test } from 'node:test';
import assert from 'node:assert/strict';
import { groupProcesses, programName } from './processes-view.ts';
import { autostartKey, serviceGroup } from './services-view.ts';

test('the program of a command line, Linux and Windows', () => {
  const linux = [
    ['/usr/bin/dockerd -H fd://', 'dockerd'],
    ['postgres: 17/main: checkpointer', 'postgres'],
    ['nginx: worker process', 'nginx'],
    ['sshd: ivan [priv]', 'sshd'],
    ['kworker/0:1H-events_highpri', 'kworker'],
    ['-bash', 'bash'],
    ['/sbin/init', 'init'],
  ];
  for (const [cmd, want] of linux) assert.equal(programName(cmd, false), want, cmd);
  const windows = [
    ['"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" --type=renderer', 'chrome.exe'],
    ['C:\\Program Files\\Linager\\linager.exe agent', 'linager.exe'],
    ['\\??\\C:\\WINDOWS\\system32\\conhost.exe 0x4', 'conhost.exe'],
    ['svchost.exe -k netsvcs', 'svchost.exe'],
    ['System Idle Process', 'System Idle Process'],
    ['nginx -s reload', 'nginx'],
  ];
  for (const [cmd, want] of windows) assert.equal(programName(cmd, true), want, cmd);
});

test('a program has the load of all its processes; the user is named only when it is one', () => {
  const p = (pid, user, cpu, rss, cmd) => ({ pid, user, cpu, mem_pct: rss / 100, rss, state: 'S', cmd });
  const list = [p(1, 'root', 1, 500, '/sbin/init'), p(2, 'www-data', 2, 100, 'nginx: worker process'), p(3, 'root', 3, 50, 'nginx: master process')];
  const [first, second] = groupProcesses(list, false, 'cpu');
  assert.deepEqual([first.name, first.cpu, first.rss, first.user, first.procs.map((x) => x.pid)], ['nginx', 5, 150, '', [3, 2]]);
  assert.equal(second.name, 'init');
  assert.deepEqual(groupProcesses(list, false, 'mem').map((g) => g.name), ['init', 'nginx']);
  assert.deepEqual(groupProcesses(list, false, 'name').map((g) => g.name), ['init', 'nginx']);
});

test('the groups of the services and the words for the start at boot', () => {
  assert.deepEqual(['failed', 'active', 'activating', 'inactive'].map(serviceGroup), ['failed', 'running', 'running', 'stopped']);
  assert.deepEqual(['enabled', 'disabled', 'static', 'masked', 'alias'].map(autostartKey), ['svc.auto.on', 'svc.auto.off', 'svc.auto.demand', 'svc.auto.masked', '']);
});

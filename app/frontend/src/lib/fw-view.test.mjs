import { test } from 'node:test';
import assert from 'node:assert/strict';
import { buildRule } from './fw-rule.ts';
import { formFromRule, setLogged } from './fw-view.ts';

const lists = [{ name: 'office', family: 'ipv4' }];
const form = (text) => formFromRule(text, (f) => buildRule(f, lists));

test('a rule of the form opens in the form again, with the counter and the log of the journal', () => {
  const cases = [
    { proto: 'tcp', port: '22', source: '192.168.1.0/24', action: 'accept', comment: 'SSH' },
    { proto: 'tcp', port: '80,443', source: '', action: 'accept', comment: '' },
    { proto: 'udp', port: '', source: '@office', action: 'drop', comment: '' },
    { proto: 'icmp', port: '', source: '', action: 'accept', comment: 'ping' },
    { proto: 'any', port: '', source: '10.0.0.7', action: 'reject', comment: '' },
  ];
  for (const f of cases) {
    const built = buildRule(f, lists);
    assert.ok(built.ok, JSON.stringify(f));
    assert.deepEqual(form(built.text), f, built.text);
    assert.deepEqual(form(setLogged(built.text, 'input', true).replace('counter', 'counter packets 5 bytes 300')), f, 'as the server lists it');
  }
});

test('a rule that says more than the form can is left to the line of nft', () => {
  for (const text of ['iifname "docker0" counter accept', 'ct state invalid drop', 'ip saddr { 1.1.1.1, 2.2.2.2 } drop', 'ip daddr 10.0.0.1 tcp dport 22 accept', 'counter drop', 'jump other', 'tcp sport 22 accept']) {
    assert.equal(form(text), null, text);
  }
});

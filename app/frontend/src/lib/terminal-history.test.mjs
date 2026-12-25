import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { filterHistory, historyInput, oneLine } from './terminal-history.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the search of the history', () => {
  const all = ['nginx -t', 'systemctl restart NGINX', 'df -h'];
  assert.deepEqual(filterHistory(all, ' nginx '), ['nginx -t', 'systemctl restart NGINX']);
  assert.equal(filterHistory(all, ''), all);
  assert.equal(oneLine('a\nb'), 'a ⏎ b');
});

test('a command of the history is typed and never run', () => {
  assert.equal(historyInput('df -h', false), 'df -h');
  assert.equal(historyInput('df -h', true), '\x1b[200~df -h\x1b[201~');
  assert.equal(historyInput('a\nb', true), '\x1b[200~a\rb\x1b[201~', 'a paste keeps the lines');
  assert.equal(historyInput('a\nb', false), null, 'without it the lines would run');
  assert.equal(historyInput('a\tb', false), 'a b', 'a tab would complete');
  for (const bad of ['a\rb', 'x\x1b[201~\ry', 'a\x03']) assert.equal(historyInput(bad, true), null, JSON.stringify(bad));
});

test('the history is a window over the terminal, of the account the terminal is opened as', () => {
  const term = read('./Terminal.svelte');
  assert.match(term, /<TerminalHistory/);
  assert.match(term, /serverApi2\.terminalHistory\(dev, user\)/);
  assert.match(term, /e\.code !== 'KeyH'/, 'Ctrl+Shift+H');
  assert.match(term, /qs\.computers\.some/, 'not on a computer of Quick Support');
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`./locales/${l}.json`));
    for (const k of ['term.history', 'term.history.of', 'term.history.search', 'term.history.empty', 'term.history.none', 'term.history.failed', 'term.history.hint', 'term.history.multiline', 'term.history.copy', 'st.audit.action.terminal.history']) assert.ok(j[k], `${l} ${k}`);
  }
});

// Run with: node --test src/lib/editor/editor.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { languageFor } from './languages.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('a file gets its language by its name and extension, a plain text none', async () => {
  for (const path of ['/etc/nginx/nginx.conf', '/etc/nginx/sites-enabled/site.conf', '/etc/ssh/sshd_config', '/root/.bashrc', '/srv/app/Dockerfile',
    '/etc/systemd/system/x.service', '/etc/netplan/50.yaml', '/var/www/index.php', '/opt/a/config.json', '/opt/a/run.sh', '/etc/x.conf', '/opt/a/app.py']) {
    assert.ok(await languageFor(path), path);
  }
  for (const path of ['/var/log/syslog', '/root/notes.txt', '/etc/hostname']) assert.equal(await languageFor(path), null, path);
});

test('the editor window uses the editor with highlighting and has the switch of wrapping, which is remembered', () => {
  const window = read('../win/EditorWindow.svelte');
  assert.match(window, /<CodeEditor bind:value=\{text\} \{path\} label=\{name\} \{wrap\} \/>/);
  assert.match(window, /aria-pressed=\{wrap\}/);
  assert.match(window, /files\.editor\.wrap/);
  assert.match(window, /localStorage\.setItem\(WRAP/);
  const editor = read('./CodeEditor.svelte');
  assert.match(editor, /EditorView\.lineWrapping/);
  assert.match(editor, /syntaxHighlighting\(highlight\)/);
});

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { archiveErrorKey, archiveName, folderOf, isZip, takeLines } from './archive.ts';

test('the lines of an answer come in pieces', () => {
  const a = takeLines('{"done":1,"total":2}\n{"done":2,');
  assert.deepEqual(a.lines, [{ done: 1, total: 2 }]);
  assert.deepEqual(takeLines(a.rest + '"total":2,"ok":true}\n'), { lines: [{ done: 2, total: 2, ok: true }], rest: '' });
});

test('names of archives and folders', () => {
  assert.ok(isZip('a.ZIP'));
  assert.ok(!isZip('.zip') && !isZip('a.tar.gz'));
  assert.equal(folderOf('site.backup.zip'), 'site.backup');
  assert.equal(archiveName([{ name: 'report.txt', dir: false }], '/root', []), 'report.zip');
  assert.equal(archiveName([{ name: '.env', dir: false }], '/root', []), '.env.zip');
  assert.equal(archiveName([{ name: 'v1.2', dir: true }], '/root', ['v1.2.zip']), 'v1.2 (2).zip');
  assert.equal(archiveName([{ name: 'a', dir: false }, { name: 'b', dir: false }], '/var/www', []), 'www.zip');
  assert.equal(archiveName([{ name: 'a', dir: false }, { name: 'b', dir: false }], '/', []), 'archive.zip');
});

test('an old agent or server is told apart from a missing file', () => {
  assert.equal(archiveErrorKey(501, 'module disabled'), 'files.zip.err.update');
  assert.equal(archiveErrorKey(404, undefined), 'files.zip.err.update');
  assert.equal(archiveErrorKey(404, 'not found'), '');
  assert.equal(archiveErrorKey(200, 'not enough disk space'), 'files.zip.err.space');
});

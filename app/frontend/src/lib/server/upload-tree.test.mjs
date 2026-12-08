import { test } from 'node:test';
import assert from 'node:assert/strict';
import { plainFiles, topFolders, walkEntries } from './upload-tree.ts';

const file = (name) => ({ isFile: true, isDirectory: false, name, file: (ok) => ok({ name }) });
const dir = (name, ...kids) => ({
  isFile: false, isDirectory: true, name,
  createReader: () => {
    let at = 0; // one entry per portion, as a long folder comes
    return { readEntries: (ok) => ok(kids.slice(at, ++at)) };
  },
});

test('a dropped folder arrives as a folder, empty ones and hidden files too', async () => {
  const d = await walkEntries([dir('site', file('.env'), dir('img', file('a.png')), dir('empty')), file('x.txt')]);
  assert.deepEqual(d.dirs, ['site', 'site/img', 'site/empty']);
  assert.deepEqual(d.files.map((f) => f.path), ['site/.env', 'site/img/a.png', 'x.txt']);
  assert.deepEqual(topFolders(d), ['site']);
});

test('a drop that is too big is refused whole', async () => {
  await assert.rejects(walkEntries([dir('a', file('1'), file('2'))], 2));
});

test('picked files keep their names', () => {
  assert.deepEqual(plainFiles([{ name: 'a' }]).files.map((f) => f.path), ['a']);
});

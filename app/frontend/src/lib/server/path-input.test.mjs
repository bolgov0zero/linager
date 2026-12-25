import { test } from 'node:test';
import assert from 'node:assert/strict';
import { canonical, goTyped, matching, shownPath, splitPath, splitTyped, typedPath } from './path-input.ts';
import { addRecent, readRecent, recentKey, writeRecent } from './recent-paths.ts';

test('a typed path of a unix panel', () => {
  assert.equal(typedPath('  /var/log/ ', '/etc', 'unix'), '/var/log');
  assert.equal(typedPath('"/opt/my app"', '/etc', 'unix'), '/opt/my app');
  assert.equal(typedPath('nginx/conf.d', '/etc', 'unix'), '/etc/nginx/conf.d', 'from the folder shown');
  assert.equal(typedPath('../var/./log', '/etc', 'unix'), '/var/log');
  assert.equal(typedPath('/a\\b', '/', 'unix'), '/a\\b', 'a backslash is a letter of a name there');
  assert.equal(typedPath('/', '/etc', 'unix'), '/');
  assert.equal(typedPath('   ', '/etc', 'unix'), '');
});

test('a typed path of a Windows server: written as on Windows, kept as the panel names it', () => {
  for (const s of ['C:\\Users\\anna', 'c:/Users/anna/', '"C:\\Users\\anna"', '/C:/Users/anna']) assert.equal(typedPath(s, '/', 'panel-win'), '/C:/Users/anna', s);
  assert.equal(typedPath('D:', '/C:/Users', 'panel-win'), '/D:');
  assert.equal(typedPath('\\Temp', '/D:/a/b', 'panel-win'), '/D:/Temp', 'from the root of the drive shown');
  assert.equal(typedPath('Desktop', '/C:/Users/anna', 'panel-win'), '/C:/Users/anna/Desktop');
  assert.equal(typedPath('/', '/C:/Users', 'panel-win'), '/', 'the list of drives');
  assert.equal(shownPath('/C:/Users/anna', 'panel-win'), 'C:\\Users\\anna');
  assert.equal(shownPath('/C:/', 'panel-win'), 'C:\\');
  assert.equal(shownPath('/', 'panel-win'), '/');
  assert.equal(shownPath('/var/log', 'unix'), '/var/log');
});

test('a typed path of the disk of a Windows computer', () => {
  assert.equal(typedPath('c:', 'D:\\x', 'local-win'), 'C:\\');
  assert.equal(typedPath('"C:\\Program Files\\"', 'D:\\x', 'local-win'), 'C:\\Program Files');
  assert.equal(typedPath('..\\y', 'D:\\x', 'local-win'), 'D:\\y');
  assert.equal(typedPath('\\\\nas\\share\\docs', 'C:\\', 'local-win'), '\\\\nas\\share\\docs');
});

test('the folder and the last name of a path', () => {
  assert.deepEqual(splitPath('/var/log', 'unix'), { parent: '/var', name: 'log' });
  assert.deepEqual(splitPath('/var', 'unix'), { parent: '/', name: 'var' });
  assert.deepEqual(splitPath('/', 'unix'), { parent: '/', name: '' });
  assert.deepEqual(splitPath('/C:/x', 'panel-win'), { parent: '/C:', name: 'x' });
  assert.deepEqual(splitPath('C:\\x', 'local-win'), { parent: 'C:\\', name: 'x' });
  assert.deepEqual(splitPath('C:\\', 'local-win'), { parent: 'C:\\', name: '' });
  assert.deepEqual(splitPath('\\\\nas\\share', 'local-win'), { parent: '\\\\nas\\share', name: '' });
});

test('what is offered while a path is typed', () => {
  assert.deepEqual(splitTyped('/var/l', 'unix'), { head: '/var/', tail: 'l' });
  assert.deepEqual(splitTyped('"C:\\Win', 'panel-win'), { head: 'C:\\', tail: 'Win' });
  assert.deepEqual(splitTyped('ngi', 'unix'), { head: '', tail: 'ngi' });
  assert.deepEqual(matching(['lib', 'Log', 'www'], 'l'), ['lib', 'Log']);
  assert.equal(matching(Array.from({ length: 20 }, (_, i) => `d${i}`), '').length, 8);
});

const disk = (tree) => async (dir) => {
  if (!(dir in tree)) throw new Error('not found');
  return tree[dir].map((n) => ({ name: n.replace(/\/$/, ''), dir: n.endsWith('/') }));
};

const panel = (tree) => {
  const seen = { at: '', picked: '' };
  const list = disk(tree);
  return {
    seen,
    list,
    open: async (d) => list(d).then(() => ((seen.at = d), true), () => false),
    select: (n) => (seen.picked = n),
  };
};

test('Enter: a folder is opened, a file opens its folder and is marked, nothing else moves the panel', async () => {
  const tree = { '/': ['etc/'], '/etc': ['nginx/'], '/etc/nginx': ['nginx.conf'] };
  let p = panel(tree);
  assert.equal(await goTyped('/etc/nginx', 'unix', p), true);
  assert.deepEqual(p.seen, { at: '/etc/nginx', picked: '' });
  p = panel(tree);
  assert.equal(await goTyped('/etc/nginx/nginx.conf', 'unix', p), true);
  assert.deepEqual(p.seen, { at: '/etc/nginx', picked: 'nginx.conf' });
  p = panel(tree);
  assert.equal(await goTyped('/etc/ngnix', 'unix', p), false);
  assert.equal(await goTyped('/etc/Nginx', 'unix', p), false, 'unix tells the case');
  assert.deepEqual(p.seen, { at: '', picked: '' });
});

test('the names of a Windows path are taken as the disk writes them', async () => {
  const tree = { '/C:': ['Users/'], '/C:/Users': ['Anna/'], '/C:/Users/Anna': ['Notes.txt'] };
  assert.equal(await canonical('/C:/users/anna', 'panel-win', disk(tree)), '/C:/Users/Anna');
  assert.equal(await canonical('/C:/users/nobody', 'panel-win', disk(tree)), '/C:/users/nobody', 'left as typed');
  assert.equal(await canonical('C:\\users', 'local-win', disk({ 'C:\\': ['Users/'] })), 'C:\\Users');
  const p = panel(tree);
  assert.equal(await goTyped('/C:/users/anna/notes.TXT', 'panel-win', p), true);
  assert.deepEqual(p.seen, { at: '/C:/Users/Anna', picked: 'Notes.txt' });
});

test('the recent paths: the newest first, no doubles, within the limits of a kept choice', () => {
  assert.deepEqual(addRecent(['/a', '/b'], '/b'), ['/b', '/a']);
  assert.equal(addRecent(Array.from({ length: 8 }, (_, i) => `/${i}`), '/new').length, 8);
  assert.deepEqual(readRecent('["/a",1]'), ['/a']);
  assert.deepEqual(readRecent('{'), []);
  assert.deepEqual(readRecent(null), []);
  const long = Array.from({ length: 8 }, (_, i) => `/${'я'.repeat(600)}${i}`);
  assert.ok(new TextEncoder().encode(writeRecent(long)).length <= 4000);
  assert.ok(readRecent(writeRecent(long)).length > 0);
  assert.ok(recentKey('x'.repeat(200)).length <= 64);
});

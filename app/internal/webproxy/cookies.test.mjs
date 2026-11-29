// Run with: node --test internal/webproxy/cookies.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import vm from 'node:vm';
import { readFileSync } from 'node:fs';

const P = 'lgrcabc123_';
const src = readFileSync(new URL('./cookies.js', import.meta.url), 'utf8').replaceAll('__LGR_PREFIX__', P);

// a document with the native accessor of cookie: a jar of "name=value" strings that the host keeps for every resource
function world(store) {
  class Document {
    get cookie() { return store.map((c) => c.split(';')[0]).join('; '); }
    set cookie(v) { store.push(String(v)); }
  }
  const window = { cookieStore: {} };
  const ctx = vm.createContext({ window, Document, Object, String, HTMLDocument: undefined });
  vm.runInContext(src, ctx);
  return { doc: new Document(), window };
}

test('a page sees only its own cookies, without the prefix, and writes them with it', () => {
  const store = ['other=1', P + 'lang=en', 'lgrcfff_theme=dark', P + 'sid=abc'];
  const { doc } = world(store);
  assert.equal(doc.cookie, 'lang=en; sid=abc');
  doc.cookie = '  mode=old; Path=/';
  assert.equal(store.at(-1), P + 'mode=old; Path=/');
  assert.equal(doc.cookie, 'lang=en; sid=abc; mode=old');
});

test('nothing is shown when the page has no cookies of its own', () => {
  const { doc } = world(['other=1']);
  assert.equal(doc.cookie, '');
});

test('the asynchronous cookie store is not offered', () => {
  const { window } = world([]);
  assert.equal(window.cookieStore, undefined);
});

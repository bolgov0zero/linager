import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the key panel of a web resource: always active, copy buttons, fill buttons off without a form, unlock window of the other lists', () => {
  const p = read('./KeyPanel.svelte');
  assert.doesNotMatch(p, /disabled=\{!canFill\}[^>]*aria-haspopup/, 'the button of the route is not turned off by the page');
  assert.match(p, /<KeyOpenForm compact/);
  for (const a of ["act(e, 'login')", "act(e, 'password')", "act(e, 'signin')"]) assert.ok(p.includes(`disabled={!canFill`) && p.includes(a), a);
  assert.match(p, /copySecret\(`\$\{e\.id\}\$\{what\}`/);
  assert.match(p, /sectionsFor\(\$vault\.entries, target, known, use\)/);
  assert.match(p, /if \(\$vault\?\.dirty\) await flush\(\);\s*if \(\$vault\?\.dirty\) return showToast/, 'a vault with unsaved changes is not closed');
});

test('a copied secret is wiped from the clipboard after 30 seconds, unless the person copied something else since', async () => {
  const src = read('./secret-clip.ts');
  assert.match(src, /SECRET_CLIP_SECONDS = 30/);
  assert.match(src, /clearInterval\(timer\);\s*secretClip\.set\(\{ id, left: SECRET_CLIP_SECONDS \}\)/, 'a new copy starts the count again');
  // the decision to wipe, re-written here as the module has it (the module itself needs a browser)
  const mayWipe = async (text, read) => {
    if (!read) return true;
    try {
      return (await read()) === text;
    } catch {
      return true;
    }
  };
  assert.equal(await mayWipe('secret', async () => 'secret'), true, 'it still holds the text');
  assert.equal(await mayWipe('secret', async () => 'something else'), false, 'the person copied something else');
  assert.equal(await mayWipe('secret', async () => { throw new Error('denied'); }), true, 'unreadable: wiped, a secret is worse left');
  assert.equal(await mayWipe('secret', undefined), true);
  assert.ok(src.includes('export async function mayWipe'), 'the module has the same function');
});

test('the texts of the key panel are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['keys.web.find', 'keys.web.login', 'keys.web.password', 'keys.web.note', 'keys.web.copyLogin', 'keys.web.copyPassword', 'keys.web.show', 'keys.web.hide', 'keys.web.copied', 'keys.web.onlyLogin', 'keys.web.onlyPassword', 'keys.web.noForm', 'keys.web.noneHint', 'keys.web.nothingFound', 'keys.web.autolock', 'keys.web.lock', 'keys.web.lockShort', 'keys.web.closeDirty']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('one key panel in a web resource, in the remote desktop and in the Assistant, open at any moment', () => {
  const web = read('../web/WebPane.svelte');
  const rdp = read('../desktop/DesktopPane.svelte');
  const asst = read('../assistant/AssistantPane.svelte');
  assert.match(web, /<KeyPanel [^>]*use="web"/);
  assert.match(rdp, /\{#if online\}<KeyPanel [^>]*use="rdp"/, 'in the RDP bar before and during the session');
  assert.match(asst, /<KeyPanel [^>]*use="uac"[^>]*canFill=\{canType\}/, 'in the Assistant bar; typing only on the sign-in screen');
  assert.ok(!read('../desktop/DesktopSession.svelte').includes('KeyPicker'), 'the old list is gone');
  const sess = read('../desktop/DesktopSession.svelte');
  assert.match(sess, /export function keyAct\(/);
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['keys.web.noFormRdp', 'keys.web.noFormAsst', 'keys.act.titleRdp', 'desk.fromKey']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('the two panels of Files: the other computer on the left, the server of the window on the right', () => {
  const s = read('../server/FilesDual.svelte');
  assert.ok(s.indexOf('class="fm-side"') < s.indexOf('class="fm-main"'));
});

test('the small buttons of the key panel are centred (the rule of the popup buttons spreads a grid), and a segmented choice in a settings block is not stretched', () => {
  const css = read('../../app.css');
  assert.match(css, /\.wkp-dt \.ib\{[^}]*justify-content:center;align-content:center/);
  assert.match(css, /\.blk>\.seg\{align-self:flex-start\}/);
});

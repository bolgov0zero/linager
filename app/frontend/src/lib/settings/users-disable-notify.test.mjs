import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('a user can be turned off and on in the list, with a confirmation, and the notice is an option of the account', () => {
  const u = read('./UsersSection.svelte');
  assert.match(u, /async function toggleDisabled\(/);
  assert.match(u, /confirmAsk\(\{ title: t\('st\.users\.disable'\)[\s\S]*danger: true/, 'turning off is confirmed');
  assert.match(u, /api\.userDisable\(u\.id, true\)/);
  assert.match(u, /api\.userDisable\(u\.id, false\)/);
  assert.match(u, /\{#if u\.disabled\}<span class="badge b-warn( mini)?">/);
  const w = read('./AccessWizard.svelte');
  assert.match(w, /const note = notify && draft\.role !== 'auditor'/, 'an auditor has no notice');
  assert.match(w, /api\.userCreate\([^\n]*, accessOfDraft\(draft\), note\)/);
  assert.match(u, /api\.userNotify\(u\.id, !u\.notify\)/, 'the switch of the card of the user');
  const card = read('./UserCard.svelte');
  assert.match(w, /if \(note !== first\.notify\) await api\.userNotify\(user\.id, note\)/);
  assert.match(card, /\{#if role !== 'auditor'\}[\s\S]*<Switch checked=\{user\.notify \?\? false\}/, 'an auditor has no notice');
  const api = read('../api.ts');
  assert.match(api, /api\/users\/\$\{id\}\/disabled/);
  assert.match(api, /api\/users\/\$\{id\}\/notify/);
});

test('the profile of an administrator has the name and the notice; nobody else sees them there', () => {
  const p = read('./ProfileSection.svelte');
  assert.match(p, /\{#if session\.role === 'admin'\}[\s\S]*st\.profile\.name[\s\S]*st\.profile\.notice[\s\S]*\{\/if\}/);
  assert.match(p, /api\.userRename\(session\.id, myName\.trim\(\)\)/);
  assert.match(p, /api\.userNotify\(session\.id, on\)/);
});

test('an account that is turned off says so at the sign-in; all the texts are in both languages', () => {
  assert.match(read('../Login.svelte'), /e\.status === 403 && e\.code === 'account is disabled'/);
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['st.users.disable', 'st.users.enable', 'st.users.disabled', 'st.users.confirmDisable', 'st.users.disabledDone', 'st.users.enabledDone', 'st.users.notify', 'st.users.notifyBadge', 'st.users.notifyHint', 'st.profile.name', 'st.profile.nameSave', 'st.profile.nameSaved', 'st.profile.notice', 'st.profile.noticeHint', 'login.err.disabled', 'st.audit.action.user.disable', 'st.audit.action.user.enable', 'st.audit.action.user.notify']) assert.ok(j[k], `${l} ${k}`);
  }
});

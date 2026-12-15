// Run with: node --test src/lib/settings/settings-redesign.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');
const sections = { app: 'AppSection', profile: 'ProfileSection', users: 'UsersSection', devices: 'DevicesSection', access: 'AccessSection', certificates: 'CertificatesSection', audit: 'AuditSection', folders: 'FoldersSection', snippets: 'SnippetsSection', quicksupport: 'QuickSupportSection', warnings: 'WarningsSection', server: 'ServerSection', connection: 'ConnectionSection', metrics: 'MetricsSection', updates: 'UpdatesSection' };

test('every page of the Settings has the head with its title and its line (the tags page gets it from the registry)', () => {
  for (const [id, file] of Object.entries(sections)) {
    const s = src(`./${file}.svelte`);
    assert.match(s, /<SetHead /, file);
    assert.doesNotMatch(s, /<h3[^>]*>\{t\('(st\.settings\.section|st\.[a-z]+\.title|aa\.title|qs\.files\.title|fld\.title)/, `${file}: the title is the head, not an h3`);
    if (id !== 'folders') assert.match(s, new RegExp(`st\\.settings\\.lead\\.${id}`), file);
  }
  assert.match(src('./TagsSection.svelte'), /<TagList page /);
  assert.match(src('./TagList.svelte'), /<SetHead /);
  assert.match(src('../win/SettingsWindow.svelte'), /st\.settings\.section\./);
});

test('the leads of all the pages and the texts of the window are in both locales', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(src(`../locales/${l}.json`));
    for (const id of [...Object.keys(sections), 'tags']) assert.ok(j[`st.settings.lead.${id}`], `${l} lead ${id}`);
    for (const k of ['st.settings.search', 'st.settings.none', 'st.profile.group.account', 'st.dev.group.gate', 'asv.nav.title', 'asv.how.confirm', 'asv.how.link', 'asv.how.ssh', 'asv.lead.confirm', 'asv.lead.link', 'asv.lead.ssh']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('the window has the search of the sections, the counters of the clients and of the update, and "About" at the foot', () => {
  const s = src('../win/SettingsWindow.svelte');
  assert.match(s, /class="field set-q"/);
  assert.match(s, /api\.devices\(\)/);
  assert.match(s, /api\.updates\(\)/);
  assert.match(s, /class="sn set-about"/);
  assert.match(s, /class="t"/); // the name of a section can be hidden by a narrow window and stay in the title
});

test('the limits of connections are a stepper with a range, not a row of numbers', () => {
  const s = src('./ConnectionSection.svelte');
  assert.match(s, /<Stepper /);
  assert.doesNotMatch(s, /role="radiogroup"/);
  const st = src('./Stepper.svelte');
  assert.match(st, /aria-label="−"/);
  assert.match(st, /Math\.min\(max, value \+ step\)/);
});

test('the roles have their colours and the window "Add device" has the guide of the ways and the heads', () => {
  assert.match(src('./UsersSection.svelte'), /b-teal/);
  assert.match(src('./UsersSection.svelte'), /b-vio/);
  const a = src('../addserver/AddServerModal.svelte');
  assert.match(a, /class="asv-how"/);
  assert.match(a, /class="asv-hd"/);
  assert.match(src('../addserver/LinkTab.svelte'), /class="asv-fcard"/);
  assert.match(src('../addserver/SshTab.svelte'), /class="asv-fcard"/);
});

test('the changes not applied are a bar at the foot of the window, in every page that applies something', () => {
  for (const f of ['ConnectionSection', 'MetricsSection', 'AccessSection', 'WarningsSection', 'ServerSection']) assert.match(src(`./${f}.svelte`), /<SetBar>/, f);
  assert.match(src('./SetBar.svelte'), /class="set-bar"/);
});

test('the pages follow the mockup: the clients are a table, the access mode a switch, the warnings have tiles, the days are steppers', () => {
  assert.match(src('./DevicesSection.svelte'), /class="tbl dev-tbl"/);
  assert.match(src('./AccessSection.svelte'), /role="radiogroup" aria-label=\{t\('aa\.mode\.label'\)\}/);
  assert.doesNotMatch(src('./AccessSection.svelte'), /class="radios"/);
  assert.match(src('./WarningsSection.svelte'), /class="set-kpis"/);
  assert.match(src('./MetricsSection.svelte'), /<Stepper /);
  assert.match(src('./ServerSection.svelte'), /<Stepper /);
  assert.match(src('./UpdServerPanel.svelte'), /class="stps"/);
  assert.match(src('./sections.ts'), /SETTINGS_INDEX/);
});

// Run with: node --test src/lib/web/web.test.mjs
// The web resources: the pack of the icons is the one the server accepts, every text that the sources use exists in both languages,
// the settings of a server have the sections of the mockup, and the tab frees its proxy when it closes.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const ru = JSON.parse(read('../locales/ru.json'));
const en = JSON.parse(read('../locales/en.json'));

test('the icons of the pack are the ones the server accepts', () => {
  const ts = [...read('./web.ts').match(/WEB_ICONS = \[([\s\S]*?)\] as const/)[1].matchAll(/'([a-z-]+)'/g)].map((m) => m[1]);
  const go = [...read('../../../../../server/api_web.go').match(/var webIcons = \[\]string\{([\s\S]*?)\}/)[1].matchAll(/"([a-z-]+)"/g)].map((m) => m[1]);
  assert.ok(ts.length >= 80 && new Set(ts).size === ts.length); // many icons, each once
  assert.deepEqual(ts, go);
});

test('every text the web sources use exists in Russian and English', () => {
  const files = ['./WebSection.svelte', './WebForm.svelte', './WebPane.svelte', './web.ts', '../console/Console.svelte', '../server/ServerSettingsModal.svelte'];
  const missing = [];
  for (const f of files) {
    for (const m of read(f).matchAll(/\bt\(\s*[`']((?:web|ssm)\.[\w.${}]+)[`']/g)) {
      const keys = m[1].includes('${') ? expand(m[1]) : [m[1]];
      for (const k of keys) for (const [l, d] of [['ru', ru], ['en', en]]) if (!d[k]) missing.push(`${f} ${l} ${k}`);
    }
  }
  assert.deepEqual(missing, []);
});
// a key with a template part: the parts the sources can fill in
function expand(k) {
  if (k.startsWith('web.why.')) return ['proxy_denied', 'no_module', 'timeout', 'unreachable'].map((x) => `web.why.${x}`);
  if (k.startsWith('web.fail.')) return ['proxy_off', 'offline', 'down', 'gone', 'failed'].flatMap((x) => [`web.fail.${x}.title`, `web.fail.${x}.text`]);
  if (k.startsWith('ssm.sec.')) return ['tags', 'autorun', 'tray', 'proxy'].map((x) => `ssm.sec.${x}`);
  throw new Error(`unknown template key ${k}`);
}

test('the languages have the same web keys', () => {
  const keys = (d) => Object.keys(d).filter((k) => /^(web|ssm\.proxy|ssm\.sec)\./.test(k)).sort();
  assert.deepEqual(keys(ru), keys(en));
  assert.ok(keys(ru).length > 80);
});

test('the settings of a server have the sections Tags, Autorun, Tray and Intermediary, for Linux and Windows servers', () => {
  const m = read('../server/ServerSettingsModal.svelte');
  const ids = [...m.match(/const SECTIONS[\s\S]*?\];/)[0].matchAll(/id: '(\w+)'/g)].map((x) => x[1]);
  assert.deepEqual(ids, ['name', 'tags', 'autorun', 'tray', 'proxy']); // the name is the administrator's
  assert.doesNotMatch(m, /server\.linux/); // Windows agents have the module too
  assert.doesNotMatch(read('./WebForm.svelte') + read('./WebSection.svelte'), /isWindows/);
  assert.match(m, /api\.setProxy\(server\.id, proxyOn, limit \? allow : ''\)/); // without the switch "limit" the list is cleared
  assert.match(m, /let limit = \$state\(server\.proxy\.allow\.trim\(\) !== ''\)/); // the list is optional: off when there is none
});

test('the tab of a resource stops its proxy when it closes, and opens it through the server first', () => {
  const p = read('./WebPane.svelte');
  assert.match(p, /onDestroy\(\(\) => \{[\s\S]*native\.webClose\(resId, String\(tabId\)\)/);
  assert.match(p, /api\.webOpen\(resId\)[\s\S]*api\.webCheckOne\(resId\)[\s\S]*native\.webOpen\(resId, cur\.address, reload, String\(tabId\), reload \? curPath : startPath, \{ mode: cur\.tls_mode, pin: cur\.tls_pin \}\)/);
  assert.match(p, /referrerpolicy="no-referrer"/); // the address of the application has a secret in it
  assert.match(p, /aria-label=\{t\('web\.refresh'\)\}/);
});

test('the dialog of a resource does not show a server that is not chosen: an empty choice has an item, one server is chosen at once', () => {
  const f = read('./WebForm.svelte');
  assert.match(f, /const choices = \$derived\(serverId \? options : \[\{ v: '', t: t\('web\.form\.pickServer'\)/);
  assert.match(f, /if \(!serverId && options\.length === 1\) serverId = options\[0\]\.v/);
  assert.match(f, /options=\{choices\}/);
});

test('the zoom of a page: steps from the list, 100% resets, kept per resource, the frame is made larger and scaled back', () => {
  const w = read('./web.ts');
  assert.match(w, /ZOOMS = \[0\.5, 0\.67, 0\.75, 0\.8, 0\.9, 1, 1\.1, 1\.25, 1\.5, 1\.75, 2\] as const/);
  const p = read('./WebPane.svelte');
  assert.match(p, /linager\.webzoom\.\$\{resId\}/);
  assert.match(p, /style="width:\{100 \/ zoom\}%;height:\{100 \/ zoom\}%;transform:scale\(\{zoom\}\)"/);
  assert.match(p, /onclick=\{\(\) => manual\(1\)\}>\{Math\.round\(zoom \* 100\)\}%/); // 100% is a scale by hand: it turns the fit off
  assert.ok(p.indexOf("t('web.refresh')") < p.indexOf('wzoom')); // Refresh is an action of the page, the scale is the view: it comes after
});

test('the key button: the page says whether it has a login form, a picked key is sent to the frame only, and web keys are the types any and rdp', () => {
  const p = read('./WebPane.svelte');
  assert.match(p, /ev\.source !== frame\.contentWindow/);
  assert.match(p, /<KeyPanel serverId=\{r\?\.server_id \?\? ''\} resourceId=\{resId\} use="web" canFill=\{form\.found\} onact=\{fillKey\} \/>/); // always active: no form only turns the fill buttons off
  assert.match(p, /postMessage\(\{ lgr: 'fill', user: action === 'password' \? undefined : accountOf\(e\), pass: action === 'login' \? undefined : e\.password, submit: action === 'signin' \}, new URL\(url\)\.origin\)/); // the origin of the frame, not "*"
  assert.match(read('../keys/vault.ts'), /\(use === 'web' && e\.type === 'rdp'\)/); // a plain RDP key is still offered to the login of a web resource
  const js = readFileSync(new URL('../../../../internal/webproxy/loginform.js', import.meta.url), 'utf8');
  assert.match(js, /ev\.source !== window\.parent/); // only the application may ask to fill
  assert.match(js, /window\.top !== window\.parent/); // only the frame right under the application runs it
});

test('the folder in the badge of a server has a class of its own: ".fp" is the bordered box of a fingerprint', () => {
  assert.match(read('./WebSection.svelte'), /<span class="sb-fp">/);
  assert.doesNotMatch(read('./WebSection.svelte'), /class="fp"/);
  assert.match(readFileSync(new URL('../../app.css', import.meta.url), 'utf8'), /\.sb \.sb-fp\{/);
});

test('the fit button uses the size the page reports; the buttons of a row stand in one centred line; a resource can be opened in the browser', () => {
  const p = read('./WebPane.svelte');
  assert.match(p, /getPref\(`linager\.webfit\.\$\{resId\}`\) !== '0'/); // on by default
  assert.match(p, /if \(!fitOn \|\| !box \|\| size\.sw <= size\.cw \+ 1\) return;/);
  assert.match(p, /function manual\(z: number\): void \{\s*setFit\(false\);/); // a scale by hand turns it off
  assert.match(p, /onclick=\{toggleFit\}/);
  assert.match(p, /setFit\(true\);\s*measuring = true;\s*setZoom\(1\);/); // the button always fits again, from the size at 100%
  assert.match(p, /postMessage\(\{ lgr: 'measure' \}/);
  assert.match(readFileSync(new URL('../../../../internal/webproxy/loginform.js', import.meta.url), 'utf8'), /m\.lgr === 'measure'[\s\S]*addEventListener\('resize', soon\)|addEventListener\('resize', soon\)[\s\S]*m\.lgr === 'measure'/);
  assert.match(p, /native\.webBrowser\(resId\)/);
  assert.match(read('./WebSection.svelte'), /<td class="ac"><div class="acw">/);
  assert.match(readFileSync(new URL('../../app.css', import.meta.url), 'utf8'), /\.web-tbl \.acw\{display:flex;align-items:center/);
  assert.match(readFileSync(new URL('../../../../internal/webproxy/loginform.js', import.meta.url), 'utf8'), /sw: sw, cw: cw/);
});

test('the route has a badge of the scheme (a key and a dot, red for http, amber for https without a check of the certificate, green for https), and the block of icons scrolls', () => {
  const p = read('./WebPane.svelte');
  // a click on the key opens the card of the certificate (the agent of the server reads it again, as the form of the resource does)
  assert.match(p, /<button class="sb sch"[^>]*onclick=\{\(\) => void toggleCert\(\)\}><Icon name="key-round" size=\{13\} \/><span class="dot" class:crit=\{!secure\} class:warn=\{unchecked\}><\/span><\/button>/);
  assert.match(p, /api\.webProbe\(r\.server_id, r\.address\)\)\.cert/);
  assert.match(p, /cert\.pin === r\.tls_pin/);
  assert.match(p, /const unchecked = \$derived\(secure && r\?\.tls_mode === 'off'\)/);
  assert.ok(p.indexOf("name={r?.icon ?? 'globe'}") < p.indexOf('class="sb sch"')); // to the right of the icon of the resource
  assert.match(readFileSync(new URL('../../app.css', import.meta.url), 'utf8'), /\.web-icons\{[^}]*max-height:\d+px;overflow-y:auto/);
});

test('the section Web is the third section of the top bar, and an operator gets no buttons to change', () => {
  assert.match(read('../Shell.svelte'), /setSection\('web'\)[\s\S]*name="waypoints"[\s\S]*t\('nav\.web'\)/);
  const s = read('./WebSection.svelte');
  assert.match(s, /\{#if admin\}<button class="btn primary"[^>]*>[^<]*<Icon name="plus"/);
  assert.match(s, /\{#if admin\}<span class="ra">/);
  assert.match(read('../console/Console.svelte'), /if \(isAdmin\(\)\) \{\s*items\.push\(\{ key: 'edit'/);
});

test('the Console keeps the web tabs: one tab per resource, and a favourite is a resource', () => {
  const st = read('../console/store.svelte.ts');
  assert.match(st, /export function openWebTab/);
  assert.match(st, /x\.mode === 'web' && x\.resId === resId/);
  assert.match(read('../console/Console.svelte'), /api\.webFavorite\(r\.id, !r\.favorite\)/);
  assert.ok(readdirSync(new URL('.', import.meta.url)).includes('WebPane.svelte'));
});

test('a link that asks for a new tab: a page of the resource is a tab of the Console, another site goes to the browser', async () => {
  const { linkTarget } = await import('./link.ts');
  const frame = 'http://127.0.0.1:50000';
  const res = 'https://192.168.44.4/admin';
  assert.deepEqual(linkTarget('http://127.0.0.1:50000/graphs?id=3&x=1#top', frame, res), { kind: 'page', path: '/graphs?id=3&x=1' });
  // a link with the real address of the resource is the same resource
  assert.deepEqual(linkTarget('https://192.168.44.4/other', frame, res), { kind: 'page', path: '/other' });
  assert.deepEqual(linkTarget('https://192.168.44.4:8443/other', frame, res), { kind: 'external', url: 'https://192.168.44.4:8443/other' });
  assert.deepEqual(linkTarget('https://example.org/help', frame, res), { kind: 'external', url: 'https://example.org/help' });
  assert.equal(linkTarget('javascript:alert(1)', frame, res), null);
  assert.equal(linkTarget('file:///etc/passwd', frame, res), null);
  assert.equal(linkTarget('not a url', frame, res), null);
});

test('the tabs of one resource: a new tab has its own path, the proxy is freed by the last one, a refresh reloads the page the tab is on', () => {
  const pane = read('./WebPane.svelte');
  assert.match(pane, /native\.webOpen\(resId, cur\.address, reload, String\(tabId\), reload \? curPath : startPath, \{ mode: cur\.tls_mode, pin: cur\.tls_pin \}\)/);
  assert.match(pane, /native\.webClose\(resId, String\(tabId\)\)/);
  assert.match(pane, /d\?\.lgr === 'open'/);
  assert.match(pane, /native\.webExternal\(target\.url\)/);
  const store = read('../console/store.svelte.ts');
  assert.match(store, /export function openWebTabAt/);
  assert.match(store, /path\?: string/);
  assert.match(read('../console/Console.svelte'), /openWebTabAt\(r\.id, r\.name, r\.server_id, r\.icon, path\)/);
  assert.match(read('../native.ts'), /webExternal/);
});

test('a resource whose certificate was refused has a screen of its own, and the dialog offers the three ways to judge a certificate', () => {
  const pane = read('./WebPane.svelte');
  assert.match(pane, /cur\.text === 'cert_changed' \|\| cur\.text === 'cert_untrusted' \? 'cert' : 'down'/);
  const form = read('./WebForm.svelte');
  assert.match(form, /const tls = \$derived<TlsMode>\(tlsChoice \|\| 'pin'\)/); // nothing chosen: the safe one
  assert.match(form, /tls_mode: tls/);
  for (const m of ['pin', 'verify', 'off']) assert.match(form, new RegExp(`v: '${m}'`));
  const web = read('./web.ts');
  assert.match(web, /'cert_changed', 'cert_untrusted'/);
  for (const lang of ['ru', 'en']) {
    const j = JSON.parse(readFileSync(new URL(`../locales/${lang}.json`, import.meta.url), 'utf8'));
    for (const k of ['web.why.cert_changed', 'web.why.cert_untrusted', 'web.fail.cert.title', 'web.fail.cert.text', 'web.scheme.httpsOff', 'web.form.tls.pin', 'web.form.tls.verify', 'web.form.tls.off', 'web.form.tls.unreadable']) assert.ok(j[k], `${lang}: ${k}`);
  }
});

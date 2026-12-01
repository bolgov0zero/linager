<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { useData, withBase } from 'vitepress';
import dict from './landing-i18n.json';
import lucide from '../../../docs/design/icons/icons.json';

const { lang } = useData();
const code = computed<'en' | 'ru'>(() => (lang.value.startsWith('ru') ? 'ru' : 'en'));
const t = (k: string): string => (dict[code.value] as Record<string, string>)[k] ?? (dict.en as Record<string, string>)[k] ?? k;
const docsLink = computed(() => withBase(code.value === 'ru' ? '/ru/introduction' : '/introduction'));
const shot = (name: string) => withBase(`/screenshots/${code.value}/${name}.png`);

const CMD = 'curl -fsSL https://raw.githubusercontent.com/bolgov0zero/linager/main/install.sh | sh';
const REPO = 'https://github.com/bolgov0zero/linager';

// ---- icons: the one set of the applications (docs/design/icons/icons.json, Lucide)
const GLYPHS = (lucide as { icons: Record<string, string> }).icons;
function icon(name: string): string {
  return `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${GLYPHS[name] ?? ''}</svg>`;
}
const FEATS: [string, string][] = [
  ['layout-dashboard', 'f1'], ['activity', 'f2'], ['terminal', 'f3'], ['folder', 'f4'], ['download', 'f5'], ['network', 'f6'],
  ['container', 'f7'], ['shield-check', 'f8'], ['lock', 'f9'], ['monitor', 'f10'], ['server-cog', 'f11'], ['smartphone', 'f12'],
  ['layout-grid', 'f13'], ['mouse-pointer-2', 'f14'], ['monitor-cog', 'f15'], ['globe', 'f16'], ['key-round', 'f17'], ['fingerprint-pattern', 'f18'],
];
const TAGS: Record<string, string> = { f12: 'new', f16: 'new', f17: 'new', f18: 'new' };
const STATS: [number, string][] = [[360, 'st.1'], [5, 'st.2'], [30, 'st.3'], [1, 'st.4']];
const TABS: [string, string, string][] = [
  ['dashboard', 's.t1', 's.c1'], ['console', 's.t8', 's.c8'], ['assistant', 's.t9', 's.c9'], ['terminal', 's.t2', 's.c2'], ['files', 's.t10', 's.c10'],
  ['firewall', 's.t3', 's.c3'], ['docker', 's.t4', 's.c4'], ['web', 's.t11', 's.c11'], ['windows-overview', 's.t6', 's.c6'], ['add-server', 's.t7', 's.c7'],
  ['access-restriction', 's.t5', 's.c5'],
];
const DOCS: [string, string][] = [
  ['install', 'download'], ['app', 'monitor'], ['ios', 'smartphone'], ['console', 'layout-grid'], ['web', 'globe'], ['keys', 'key-round'],
  ['windows', 'monitor-cog'], ['access', 'shield-check'], ['devices', 'fingerprint-pattern'], ['security', 'lock'], ['updates', 'refresh-cw'], ['architecture', 'network'],
];
const docHref = (id: string) => withBase((code.value === 'ru' ? '/ru/' : '/') + id);

// ---- live mini dashboard
interface Srv { n: string; c: number; r: number; d: number; k: string; os?: string }
const servers = reactive<Srv[]>([
  { n: 'web-01', c: 35, r: 52, d: 41, k: '' },
  { n: 'web-02', c: 28, r: 47, d: 38, k: 'w' },
  { n: 'db-01', c: 91, r: 86, d: 72, k: 'c' },
  { n: 'office-pc', c: 12, r: 31, d: 22, k: '', os: 'WINDOWS' },
]);
const bars = (v: number) => Array.from({ length: 20 }, (_, i) => i < Math.round(v / 5));
const barCls = (v: number) => (v > 85 ? 'crit' : v > 65 ? 'warn' : '');

// ---- state
const root = ref<HTMLElement | null>(null);
const counters = reactive<number[]>(STATS.map(() => 0));
const tab = ref(0);
const typed = ref('');
const copied = ref(false);
const ready = ref(false);
let liveTimer: ReturnType<typeof setInterval> | undefined;
let autoTimer: ReturnType<typeof setInterval> | undefined;
let typeRun = 0;
const observers: IntersectionObserver[] = [];

const reduced = () => typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;

function copy(): void {
  navigator.clipboard?.writeText(CMD).catch(() => {});
  copied.value = true;
  setTimeout(() => (copied.value = false), 1400);
}

const TERM: [string, string][] = [
  ['b', '$ sudo linager install'],
  ['m', '? Role: [S]erver / [C]lient   S'],
  ['g', '✔ PostgreSQL ready (localhost, scram-sha-256)'],
  ['g', '✔ Keys and certificates created'],
  ['g', '✔ Administrator "admin" created'],
  ['g', '✔ linager-server.service started'],
  ['b', '  Application: 203.0.113.10:8443'],
  ['b', '  Fingerprint: SHA256:Qm4x…r9Lw'],
  ['m', 'Done. Press Enter to open the Linager menu (the same as typing linager)...'],
];
const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;');

function runTyped(): void {
  const my = ++typeRun;
  let line = 0;
  let pos = 0;
  let html = '';
  if (reduced()) {
    typed.value = TERM.map(([c, s]) => `<span class="${c}">${esc(s)}</span>`).join('\n');
    return;
  }
  const step = (): void => {
    if (my !== typeRun) return;
    if (line >= TERM.length) {
      typed.value = html + '<span class="caret"></span>';
      return;
    }
    const [c, s] = TERM[line];
    if (s.startsWith('$')) {
      pos++;
      typed.value = html + `<span class="${c}">${esc(s.slice(0, pos))}</span><span class="caret"></span>`;
      if (pos >= s.length) {
        html += `<span class="${c}">${esc(s)}</span>\n`;
        line++;
        pos = 0;
        setTimeout(step, 500);
      } else setTimeout(step, 32);
    } else {
      html += `<span class="${c}">${esc(s)}</span>\n`;
      typed.value = html + '<span class="caret"></span>';
      line++;
      setTimeout(step, 420);
    }
  };
  step();
}

onMounted(() => {
  ready.value = true;
  const el = root.value!;
  if (!reduced()) liveTimer = setInterval(() => {
    for (const s of servers) {
      s.c = Math.max(3, Math.min(97, s.c + (Math.random() - 0.5) * 14));
      s.r = Math.max(10, Math.min(95, s.r + (Math.random() - 0.5) * 3));
    }
  }, 1400);

  const reveal = new IntersectionObserver((es) => {
    for (const e of es) if (e.isIntersecting) { e.target.classList.add('in'); reveal.unobserve(e.target); }
  }, { threshold: 0.15 });
  el.querySelectorAll('.reveal').forEach((n) => reveal.observe(n));
  observers.push(reveal);

  const count = new IntersectionObserver((es) => {
    for (const e of es) {
      if (!e.isIntersecting) continue;
      count.unobserve(e.target);
      const i = Number((e.target as HTMLElement).dataset.i);
      const to = STATS[i][0];
      if (reduced()) { counters[i] = to; continue; }
      const t0 = performance.now();
      const f = (now: number): void => {
        const p = Math.min(1, (now - t0) / 1100);
        counters[i] = Math.round(to * (1 - Math.pow(1 - p, 3)));
        if (p < 1) requestAnimationFrame(f);
      };
      requestAnimationFrame(f);
    }
  }, { threshold: 0.6 });
  el.querySelectorAll('[data-i]').forEach((n) => count.observe(n));
  observers.push(count);

  const term = new IntersectionObserver((es) => {
    for (const e of es) if (e.isIntersecting) { term.disconnect(); runTyped(); }
  }, { threshold: 0.4 });
  const tp = el.querySelector('.term');
  if (tp) term.observe(tp);
  observers.push(term);

  const stage = new IntersectionObserver((es) => {
    for (const e of es) {
      clearInterval(autoTimer);
      if (e.isIntersecting && !reduced()) autoTimer = setInterval(() => (tab.value = (tab.value + 1) % TABS.length), 4500);
    }
  }, { threshold: 0.4 });
  const st = el.querySelector('.stage');
  if (st) stage.observe(st);
  observers.push(stage);
});

onBeforeUnmount(() => {
  clearInterval(liveTimer);
  clearInterval(autoTimer);
  typeRun++;
  observers.forEach((o) => o.disconnect());
});

function pick(i: number): void {
  clearInterval(autoTimer);
  tab.value = i;
}
</script>

<template>
  <div ref="root" class="lg" :class="{ js: ready }">
    <section class="hero">
      <div class="wrap hero-grid">
        <div>
          <span class="eyebrow">{{ t('hero.eyebrow') }}</span>
          <h1>{{ t('hero.h1') }}<span class="cur"></span></h1>
          <p class="lead">{{ t('hero.lead') }}</p>
          <div class="cta">
            <a class="btn primary" href="#install">{{ t('hero.install') }}</a>
            <a class="btn" :href="docsLink">{{ t('hero.docs') }} →</a>
          </div>
          <div class="cmd">
            <code><b>$</b> {{ CMD }}</code>
            <button type="button" @click="copy">{{ copied ? t('copied') : t('copy') }}</button>
          </div>
          <div class="meta">
            <span><i class="dot ok"></i> {{ t('hero.m1') }}</span>
            <span><i class="dot ok"></i> {{ t('hero.m2') }}</span>
            <span><i class="dot ok"></i> {{ t('hero.m3') }}</span>
          </div>
        </div>
        <div class="live card" aria-hidden="true">
          <div class="bar"><i></i><i></i><i></i><span>{{ t('live.title') }}</span></div>
          <div class="grid">
            <div v-for="s in servers" :key="s.n" class="sc" :class="s.k">
              <h4><i class="dot" :class="s.k === 'c' ? 'crit' : s.k === 'w' ? 'warn' : 'ok'"></i>{{ s.n }}<span class="os" :class="{ win: s.os }">{{ s.os ?? 'LINUX' }}</span></h4>
              <div class="row"><span>CPU</span><div class="pbar" :class="barCls(s.c)"><i v-for="(on, i) in bars(s.c)" :key="i" :class="{ on }"></i></div><b>{{ Math.round(s.c) }}%</b></div>
              <div class="row"><span>RAM</span><div class="pbar" :class="s.r > 85 ? 'crit' : ''"><i v-for="(on, i) in bars(s.r)" :key="i" :class="{ on }"></i></div><b>{{ Math.round(s.r) }}%</b></div>
              <div class="row"><span>DISK</span><div class="pbar"><i v-for="(on, i) in bars(s.d)" :key="i" :class="{ on }"></i></div><b>{{ Math.round(s.d) }}%</b></div>
            </div>
          </div>
          <div class="toast">{{ t('live.toast') }}</div>
        </div>
      </div>
    </section>

    <section class="stats">
      <div class="wrap stats-grid">
        <div v-for="(s, i) in STATS" :key="i" class="stat"><b :data-i="i">{{ counters[i] }}</b><span>{{ t(s[1]) }}</span></div>
      </div>
    </section>

    <section class="sec">
      <div class="wrap">
        <span class="eyebrow">{{ t('f.eyebrow') }}</span>
        <h2>{{ t('f.h2') }}</h2>
        <p class="lead">{{ t('f.lead') }}</p>
        <div class="fgrid">
          <div v-for="(f, i) in FEATS" :key="f[1]" class="card feat reveal" :style="{ '--d': (i % 3) * 0.08 + 's' }">
            <div class="ic" v-html="icon(f[0])"></div>
            <h3>{{ t(f[1] + '.t') }} <span v-if="TAGS[f[1]]" class="new">{{ t(TAGS[f[1]]) }}</span></h3>
            <p>{{ t(f[1] + '.p') }}</p>
          </div>
        </div>
      </div>
    </section>

    <section class="sec how">
      <div class="wrap">
        <span class="eyebrow">{{ t('h.eyebrow') }}</span>
        <h2>{{ t('h.h2') }}</h2>
        <p class="lead">{{ t('h.lead') }}</p>
        <div class="card diagram reveal">
          <svg viewBox="0 0 900 300" role="img" aria-label="architecture">
            <g><rect class="box" x="10" y="105" width="200" height="80" /><text class="tt" x="110" y="138" text-anchor="middle">{{ t('h.app') }}</text><text x="110" y="160" text-anchor="middle" fill="var(--muted)">{{ t('h.app2') }}</text></g>
            <g>
              <rect class="box dark" x="430" y="60" width="190" height="170" />
              <text class="tt inv" x="525" y="105" text-anchor="middle">{{ t('h.server') }}</text>
              <text class="sub" x="525" y="125" text-anchor="middle">{{ t('h.server2') }}</text>
              <rect class="dbbox" x="450" y="150" width="150" height="62" />
              <text class="acc" x="525" y="176" text-anchor="middle">{{ t('h.db') }}</text>
              <text class="sub" x="525" y="196" text-anchor="middle">{{ t('h.db2') }}</text>
            </g>
            <g v-for="(a, i) in [['h.a1', 40], ['h.a2', 130], ['h.a3', 220]]" :key="i"><rect class="box" x="700" :y="a[1]" width="190" height="56" /><text class="tt" x="795" :y="(a[1] as number) + 34" text-anchor="middle">{{ t(a[0] as string) }}</text></g>
            <path class="ln" d="M210 145 H430" /><text x="320" y="133" text-anchor="middle" fill="var(--muted)">{{ t('h.l1') }}</text>
            <path class="ln" d="M700 68 H660 V110 H620" /><path class="ln" d="M700 158 H620" /><path class="ln" d="M700 248 H660 V190 H620" />
            <rect class="pk" width="8" height="8" x="-4" y="-4"><animateMotion dur="3s" repeatCount="indefinite" path="M210 145 H430" /></rect>
            <rect class="pk" width="8" height="8" x="-4" y="-4"><animateMotion dur="2.4s" repeatCount="indefinite" path="M700 68 H660 V110 H620" /></rect>
            <rect class="pk" width="8" height="8" x="-4" y="-4"><animateMotion dur="2.8s" begin="-1s" repeatCount="indefinite" path="M700 158 H620" /></rect>
            <rect class="pk" width="8" height="8" x="-4" y="-4"><animateMotion dur="3.2s" begin="-2s" repeatCount="indefinite" path="M700 248 H660 V190 H620" /></rect>
            <text x="660" y="285" text-anchor="middle" fill="var(--muted)">{{ t('h.l2') }}</text>
          </svg>
        </div>
        <div class="points">
          <div class="reveal"><b>{{ t('h.p1b') }}</b>{{ t('h.p1') }}</div>
          <div class="reveal" style="--d: 0.1s"><b>{{ t('h.p2b') }}</b>{{ t('h.p2') }}</div>
          <div class="reveal" style="--d: 0.2s"><b>{{ t('h.p3b') }}</b>{{ t('h.p3') }}</div>
        </div>
      </div>
    </section>

    <section class="sec">
      <div class="wrap">
        <span class="eyebrow">{{ t('s.eyebrow') }}</span>
        <h2>{{ t('s.h2') }}</h2>
        <p class="lead">{{ t('s.lead') }}</p>
        <div class="tabs" role="tablist">
          <button v-for="(tb, i) in TABS" :key="tb[0]" type="button" role="tab" :aria-selected="tab === i" @click="pick(i)">{{ t(tb[1]) }}</button>
        </div>
        <div class="card shot reveal">
          <div class="chrome"><i></i><i></i><i></i><span>Linager</span></div>
          <div class="stage"><img v-for="(tb, i) in TABS" :key="tb[0]" :class="{ on: tab === i }" :src="shot(tb[0])" alt="" loading="lazy" /></div>
        </div>
        <p class="cap">{{ t(TABS[tab][2]) }}</p>
      </div>
    </section>

    <section class="sec" style="padding-top: 20px">
      <div class="wrap spot">
        <div>
          <span class="eyebrow">{{ t('k.eyebrow') }}</span>
          <h2>{{ t('k.h2') }}</h2>
          <p class="lead">{{ t('k.lead') }}</p>
          <ul class="checks">
            <li v-for="n in 5" :key="n" class="reveal" :style="{ '--d': n * 0.07 + 's' }">{{ t('k.' + n) }}</li>
          </ul>
        </div>
        <div class="card reveal"><img alt="" style="display: block; width: 100%" :src="shot('console')" loading="lazy" /></div>
      </div>
    </section>

    <section class="sec" style="padding-top: 20px">
      <div class="wrap spot rev">
        <div>
          <span class="eyebrow">{{ t('r.eyebrow') }}</span>
          <h2>{{ t('r.h2') }}</h2>
          <p class="lead">{{ t('r.lead') }}</p>
          <ul class="checks">
            <li v-for="n in 5" :key="n" class="reveal" :style="{ '--d': n * 0.07 + 's' }">{{ t('r.' + n) }}</li>
          </ul>
        </div>
        <div class="card reveal"><img alt="" style="display: block; width: 100%" :src="shot('assistant')" loading="lazy" /></div>
      </div>
    </section>

    <section class="sec" style="padding-top: 20px">
      <div class="wrap spot">
        <div>
          <span class="eyebrow">{{ t('v.eyebrow') }}</span>
          <h2>{{ t('v.h2') }}</h2>
          <p class="lead">{{ t('v.lead') }}</p>
          <ul class="checks">
            <li v-for="n in 5" :key="n" class="reveal" :style="{ '--d': n * 0.07 + 's' }">{{ t('v.' + n) }}</li>
          </ul>
        </div>
        <div class="card reveal"><img alt="" style="display: block; width: 100%" :src="shot('web')" loading="lazy" /></div>
      </div>
    </section>

    <section class="sec" style="padding-top: 20px">
      <div class="wrap spot rev">
        <div>
          <span class="eyebrow">{{ t('x.eyebrow') }}</span>
          <h2>{{ t('x.h2') }}</h2>
          <p class="lead">{{ t('x.lead') }}</p>
          <ul class="checks">
            <li v-for="n in 5" :key="n" class="reveal" :style="{ '--d': n * 0.07 + 's' }">{{ t('x.' + n) }}</li>
          </ul>
        </div>
        <div class="card reveal"><img alt="" style="display: block; width: 100%" :src="shot('windows-overview')" loading="lazy" /></div>
      </div>
    </section>

    <section class="sec" style="padding-top: 20px">
      <div class="wrap spot">
        <div>
          <span class="eyebrow">{{ t('a.eyebrow') }}</span>
          <h2>{{ t('a.h2') }}</h2>
          <p class="lead">{{ t('a.lead') }}</p>
          <ul class="checks">
            <li v-for="n in 5" :key="n" class="reveal" :style="{ '--d': n * 0.07 + 's' }">{{ t('a.' + n) }}</li>
          </ul>
        </div>
        <div class="card reveal"><img alt="" style="display: block; width: 100%" :src="shot('access-journal')" loading="lazy" /></div>
      </div>
    </section>

    <section class="sec">
      <div class="wrap spot rev">
        <div>
          <span class="eyebrow">{{ t('m.eyebrow') }}</span>
          <h2>{{ t('m.h2') }}</h2>
          <p class="lead">{{ t('m.lead') }}</p>
          <ul class="checks">
            <li v-for="n in 5" :key="n" class="reveal" :style="{ '--d': n * 0.07 + 's' }">{{ t('m.' + n) }}</li>
          </ul>
        </div>
        <div class="phones reveal">
          <img alt="" :src="shot('ios-servers')" loading="lazy" />
          <img alt="" :src="shot('ios-server')" loading="lazy" />
          <img alt="" :src="shot('ios-dark-terminal')" loading="lazy" />
        </div>
      </div>
    </section>

    <section id="docs" class="sec">
      <div class="wrap">
        <span class="eyebrow">{{ t('d.eyebrow') }}</span>
        <h2>{{ t('d.h2') }}</h2>
        <p class="lead">{{ t('d.lead') }}</p>
        <div class="dgrid">
          <a v-for="(dc, i) in DOCS" :key="dc[0]" class="card doc reveal" :style="{ '--d': (i % 4) * 0.06 + 's' }" :href="docHref(dc[0])">
            <span class="ic" v-html="icon(dc[1])"></span>
            <b>{{ t('dd.' + dc[0] + '.t') }}</b>
            <span>{{ t('dd.' + dc[0] + '.p') }}</span>
          </a>
        </div>
        <p class="docs-all reveal"><a class="btn primary" :href="docsLink">{{ t('d.all') }} →</a></p>
      </div>
    </section>

    <section id="install" class="sec how">
      <div class="wrap">
        <span class="eyebrow">{{ t('i.eyebrow') }}</span>
        <h2>{{ t('i.h2') }}</h2>
        <p class="lead">{{ t('i.lead') }}</p>
        <div class="steps">
          <div v-for="n in 3" :key="n" class="card step reveal" :style="{ '--d': (n - 1) * 0.1 + 's' }">
            <h3>{{ t('i.' + n + 't') }}</h3>
            <p>{{ t('i.' + n + 'p') }}</p>
          </div>
        </div>
        <h3 class="ways-h reveal">{{ t('w.h3') }}</h3>
        <div class="steps ways">
          <div v-for="n in 3" :key="'w' + n" class="card step reveal" :style="{ '--d': (n - 1) * 0.1 + 's' }">
            <h3>{{ t('w.' + n + 't') }}</h3>
            <p>{{ t('w.' + n + 'p') }}</p>
          </div>
        </div>
        <p class="menu-note reveal">{{ t('w.menu') }}</p>
        <div class="term reveal"><div class="tb"><i></i><i></i><i></i></div><pre v-html="typed"></pre></div>
        <div class="platforms"><span>Debian 12</span><span>Debian 13</span><span>Ubuntu 22.04</span><span>Ubuntu 24.04</span><span>Ubuntu 26.04</span><span>amd64</span><span>arm64 (agent)</span><span>Windows 10/11 · Server 2016+ (agent)</span></div>
      </div>
    </section>

    <section class="cta-band">
      <div class="wrap">
        <h2>{{ t('c.h2') }}</h2>
        <p>{{ t('c.p') }}</p>
        <div class="cta-row">
          <a class="btn" href="#install">{{ t('hero.install') }}</a>
          <a class="btn" :href="docsLink">{{ t('hero.docs') }} →</a>
          <a class="btn" :href="REPO" target="_blank" rel="noopener">GitHub ↗</a>
        </div>
      </div>
    </section>
  </div>
</template>

<style>
.lg{
  --bg:var(--lg-bg);--bg2:var(--lg-bg2);--surface:var(--lg-surface);--ink:var(--lg-ink);--muted:var(--lg-muted);--text2:var(--lg-text2);--line:var(--lg-border);--line-h:var(--lg-border-h);
  --accent:var(--lg-accent);--accent-t:var(--lg-accent-t);--accent-soft:var(--lg-accent-soft);--good:var(--lg-good);--warn:var(--lg-warn);--crit:var(--lg-crit);
  --track:var(--lg-track);--term:var(--lg-term);--term-ink:var(--lg-term-ink);--shadow:var(--lg-shadow);--r:var(--lg-radius);--rs:var(--lg-radius-sm);
  font-family:var(--lg-sans);font-size:15px;line-height:1.6;color:var(--ink);background:var(--bg);
}
.lg *{box-sizing:border-box}
.lg h1,.lg h2,.lg h3,.lg h4,.lg p,.lg ul{margin:0;border:0;padding:0}
.lg a{text-decoration:none}
.lg .wrap{max-width:1180px;margin:0 auto;padding-left:max(20px,env(safe-area-inset-left,0px));padding-right:max(20px,env(safe-area-inset-right,0px))}
.lg .muted{color:var(--muted)}
.lg .card{background:var(--surface);border:1px solid var(--line-h);border-radius:var(--r);box-shadow:var(--shadow)}
.lg .eyebrow{font-size:12.5px;font-weight:500;letter-spacing:.1em;text-transform:uppercase;color:var(--accent-t)}
.lg .sec{padding:88px 0}
.lg .sec h2{font-weight:500;font-size:clamp(28px,3.6vw,40px);line-height:1.12;margin:10px 0 14px;letter-spacing:-.02em}
.lg .sec .lead{max-width:640px;color:var(--text2);font-size:16.5px}
.lg .dot{display:inline-block;width:8px;height:8px;border-radius:50%;background:currentColor}
.lg .ok{color:var(--good)}.lg .warn{color:var(--warn)}.lg .crit{color:var(--crit)}
.lg.js .reveal{opacity:0;transform:translateY(18px);transition:opacity .6s ease,transform .6s ease;transition-delay:var(--d,0s)}
.lg.js .reveal.in{opacity:1;transform:none}
.lg .btn{display:inline-flex;align-items:center;justify-content:center;gap:8px;height:42px;padding:0 18px;background:var(--surface);color:var(--ink);border:1px solid var(--line-h);border-radius:var(--rs);cursor:pointer;font-family:inherit;font-weight:500;font-size:15px;line-height:1;white-space:nowrap;transition:background .15s,border-color .15s,transform .15s}
.lg .btn:hover{background:var(--bg2);border-color:var(--lg-muted)}
.lg .btn:active{transform:translateY(1px)}
.lg .btn.primary{background:var(--accent);color:var(--lg-accent-fg);border-color:var(--accent)}
.lg .btn.primary:hover{filter:brightness(1.08)}

.lg .pbar{display:grid;grid-template-columns:repeat(20,1fr);gap:2px;height:6px}
.lg .pbar i{background:var(--track);border-radius:2px;transition:background .25s}
.lg .pbar i.on{background:var(--accent)}
.lg .pbar.warn i.on{background:var(--warn)}
.lg .pbar.crit i.on{background:var(--crit)}

/* hero */
.lg .hero{position:relative;overflow:hidden;padding:80px 0 92px;border-bottom:1px solid var(--line)}
.lg .hero::before{content:"";position:absolute;inset:-20% -10% auto auto;width:70%;height:120%;background:radial-gradient(closest-side,var(--accent-soft),transparent 72%);pointer-events:none}
.lg .hero-grid{position:relative;display:grid;grid-template-columns:1.05fr .95fr;gap:52px;align-items:center}
.lg .hero h1{font-weight:500;font-size:clamp(38px,5.6vw,66px);line-height:1.04;letter-spacing:-.035em;margin:14px 0 20px}
.lg .hero h1 .cur{display:inline-block;width:.1em;height:.78em;background:var(--accent);margin-left:8px;vertical-align:-.04em;border-radius:2px;animation:lgblink 1s steps(1) infinite}
@keyframes lgblink{50%{opacity:0}}
.lg .hero p.lead{font-size:17px;color:var(--text2);max-width:540px}
.lg .cta{display:flex;flex-wrap:wrap;gap:12px;margin:28px 0 22px}
.lg .cmd{display:flex;max-width:560px;background:var(--term);color:var(--term-ink);border:1px solid var(--line-h);border-radius:var(--rs);overflow:hidden}
.lg .cmd code{flex:1;min-width:0;padding:11px 14px;font-family:var(--lg-mono);font-size:14px;white-space:pre-wrap;word-break:break-all;background:none;color:inherit;border:0}
.lg .cmd code b{color:#6f9cff;font-weight:400}
.lg .cmd button{align-self:stretch;border:0;border-left:1px solid #2b2d32;background:#1d1f23;color:#eceae8;padding:0 16px;cursor:pointer;font-family:inherit;font-weight:500;font-size:13.5px}
.lg .cmd button:hover{background:#6f9cff;color:#0e1730}
.lg .meta{display:flex;flex-wrap:wrap;gap:8px 18px;margin-top:20px;font-size:13px;color:var(--muted)}
.lg .live{position:relative;transform:rotate(-1.2deg);animation:lgfloat 7s ease-in-out infinite;box-shadow:var(--lg-shadow-pop)}
@keyframes lgfloat{50%{transform:rotate(-1.2deg) translateY(-8px)}}
.lg .live .bar{display:flex;align-items:center;gap:6px;padding:10px 14px;border-bottom:1px solid var(--line);font-size:12.5px;color:var(--muted)}
.lg .live .bar i{width:10px;height:10px;border-radius:50%;background:var(--track)}
.lg .live .bar span{margin-left:8px}
.lg .live .grid{display:grid;grid-template-columns:1fr 1fr;gap:12px;padding:14px}
.lg .sc{border:1px solid var(--line-h);border-radius:var(--rs);padding:11px 13px;background:var(--surface);position:relative;overflow:hidden}
.lg .sc.w{border-color:color-mix(in srgb,var(--warn) 55%,var(--line-h))}.lg .sc.c{border-color:color-mix(in srgb,var(--crit) 55%,var(--line-h))}
.lg .sc h4{font-weight:500;font-size:15px;display:flex;align-items:center;gap:8px}
.lg .sc h4 .os{margin-left:auto;border-radius:5px;background:var(--lg-accent-soft);color:var(--ok-t,var(--good));font-size:10px;font-weight:600;letter-spacing:.05em;padding:1px 6px}
.lg .sc h4 .os.win{color:var(--accent-t)}
.lg .sc .row{display:grid;grid-template-columns:34px 1fr 38px;gap:8px;align-items:center;font-size:11.5px;color:var(--muted);margin-top:7px}
.lg .sc .row b{font-weight:500;color:var(--ink);text-align:right}
.lg .live .toast{position:absolute;right:-14px;bottom:-20px;background:var(--ink);color:var(--bg);padding:10px 14px;font-size:13px;border-radius:var(--rs);box-shadow:var(--lg-shadow-pop);animation:lgpop 6s ease-in-out infinite}
@keyframes lgpop{0%,8%{opacity:0;transform:translateY(10px)}14%,80%{opacity:1;transform:none}90%,100%{opacity:0;transform:translateY(10px)}}

/* stats */
.lg .stats{background:var(--bg2);border-bottom:1px solid var(--line)}
.lg .stats-grid{display:grid;grid-template-columns:repeat(4,1fr)}
.lg .stat{padding:30px 20px;border-left:1px solid var(--line)}
.lg .stat:first-child{border-left:0}
.lg .stat b{display:block;font-weight:500;font-size:clamp(34px,4.4vw,48px);line-height:1;letter-spacing:-.03em;color:var(--accent-t)}
.lg .stat span{display:block;margin-top:8px;font-size:13.5px;color:var(--muted)}

/* features */
.lg .fgrid{display:grid;grid-template-columns:repeat(3,1fr);gap:18px;margin-top:40px}
.lg .feat{padding:22px;transition:transform .15s,border-color .15s,opacity .6s}
.lg .feat:hover{transform:translateY(-2px);border-color:var(--accent)}
.lg .feat .ic{width:42px;height:42px;border-radius:10px;display:grid;place-items:center;background:var(--accent-soft);color:var(--accent-t);margin-bottom:14px}
.lg .feat .ic svg{width:22px;height:22px}
.lg .feat h3{font-weight:500;font-size:18px;margin-bottom:6px;display:flex;gap:8px;align-items:center;letter-spacing:-.01em}
.lg .feat p{color:var(--text2);font-size:14.5px}
.lg .new{padding:1px 8px;border-radius:99px;background:var(--accent);color:var(--lg-accent-fg);font-size:10.5px;font-weight:600;letter-spacing:.05em;text-transform:uppercase}

/* how */
.lg .how{background:var(--bg2);border-block:1px solid var(--line)}
.lg .diagram{margin-top:40px;padding:22px;background:var(--surface)}
.lg .diagram svg{display:block;width:100%;height:auto}
.lg .diagram text{font-family:var(--lg-sans);font-size:12.5px;fill:var(--ink)}
.lg .diagram .tt{font-weight:500;font-size:15px}
.lg .diagram .box{fill:var(--bg);stroke:var(--line-h);stroke-width:1.5;rx:10}
.lg .diagram .box.dark{fill:var(--term);stroke:var(--term)}
.lg .diagram .inv{fill:#eceae8}
.lg .diagram .sub{fill:#8a8d94}
.lg .diagram .acc{fill:#6f9cff}
.lg .diagram .dbbox{fill:none;stroke:#6f9cff;stroke-width:1.5;rx:8}
.lg .diagram .ln{stroke:var(--muted);stroke-width:1.5;stroke-dasharray:5 6;fill:none;animation:lgdash 1.4s linear infinite}
@keyframes lgdash{to{stroke-dashoffset:-22}}
.lg .diagram .pk{fill:var(--accent);rx:2}
.lg .points{display:grid;grid-template-columns:repeat(3,1fr);gap:20px;margin-top:26px}
.lg .points div{border-left:3px solid var(--accent);padding-left:14px;font-size:14.5px;color:var(--text2)}
.lg .points b{display:block;color:var(--ink);font-weight:500;font-size:16.5px;margin-bottom:2px}

/* screenshots */
.lg .tabs{display:flex;flex-wrap:wrap;gap:6px;margin:32px 0 18px}
.lg .tabs button{height:34px;padding:0 14px;border:1px solid var(--line-h);border-radius:99px;background:var(--surface);color:var(--text2);cursor:pointer;font-family:inherit;font-weight:500;font-size:14px;transition:background .15s,color .15s}
.lg .tabs button:hover{color:var(--ink);background:var(--bg2)}
.lg .tabs button[aria-selected=true]{background:var(--ink);color:var(--bg);border-color:var(--ink)}
.lg .shot{position:relative;overflow:hidden;box-shadow:var(--lg-shadow-pop)}
.lg .shot .chrome{display:flex;gap:6px;align-items:center;padding:10px 14px;border-bottom:1px solid var(--line);font-size:12.5px;color:var(--muted);background:var(--bg2)}
.lg .shot .chrome i{width:10px;height:10px;border-radius:50%;background:var(--track);border:1px solid var(--line-h)}
.lg .shot .chrome span{margin:0 auto;transform:translateX(-24px)}
.lg .shot .stage{position:relative;aspect-ratio:2720/1700;background:var(--bg)}
.lg .shot img{position:absolute;inset:0;width:100%;height:100%;object-fit:cover;object-position:top;opacity:0;transform:scale(1.012);transition:opacity .5s,transform .8s;border:0;box-shadow:none;border-radius:0}
.lg .shot img.on{opacity:1;transform:none}
.lg .cap{margin-top:14px;color:var(--text2);font-size:14.5px;min-height:46px}

/* spotlight */
.lg .spot{display:grid;grid-template-columns:.9fr 1.1fr;gap:48px;align-items:center}
.lg .spot.rev>:first-child{order:2}
.lg .spot .card{overflow:hidden}
.lg .spot .card img{display:block;width:100%;border:0;box-shadow:none;border-radius:0}
.lg .phones{display:flex;gap:14px;justify-content:center;align-items:flex-start}
.lg .phones img{width:calc(33.3% - 10px);max-width:230px;height:auto;filter:drop-shadow(0 14px 22px rgba(30,28,20,.22))}
.lg .phones img:nth-child(2){margin-top:34px}
.lg .checks{list-style:none;padding:0;margin:22px 0 0;display:grid;gap:11px}
.lg .checks li{display:flex;gap:11px;align-items:flex-start;font-size:14.5px;color:var(--text2)}
.lg .checks li::before{content:"";flex:none;width:16px;height:16px;margin-top:4px;border-radius:50%;background:var(--accent-soft) url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 16 16' fill='none' stroke='%232f6fed' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m4.5 8.5 2.2 2.2 4.8-5'/%3E%3C/svg%3E") center/100% no-repeat}

/* documentation */
.lg .dgrid{display:grid;grid-template-columns:repeat(4,1fr);gap:14px;margin-top:36px}
.lg .doc{display:flex;flex-direction:column;gap:4px;padding:18px;color:var(--ink);transition:transform .15s,border-color .15s,opacity .6s}
.lg .doc:hover{transform:translateY(-2px);border-color:var(--accent)}
.lg .doc .ic{width:34px;height:34px;border-radius:9px;display:grid;place-items:center;background:var(--accent-soft);color:var(--accent-t);margin-bottom:8px}
.lg .doc .ic svg{width:19px;height:19px}
.lg .doc b{font-weight:500;font-size:15.5px}
.lg .doc>span:last-child{font-size:13.5px;color:var(--muted);line-height:1.45}
.lg .docs-all{margin-top:28px}

/* install */
.lg .steps{display:grid;grid-template-columns:repeat(3,1fr);gap:20px;margin-top:44px;counter-reset:s}
.lg .step{padding:24px 22px 22px;position:relative}
.lg .step::before{counter-increment:s;content:counter(s);position:absolute;top:-15px;left:20px;width:30px;height:30px;border-radius:50%;display:grid;place-items:center;background:var(--accent);color:var(--lg-accent-fg);font-weight:600;font-size:14px}
.lg .step h3{font-weight:500;font-size:18px;margin:6px 0 8px;letter-spacing:-.01em}
.lg .step p{color:var(--text2);font-size:14.5px}
.lg .ways-h{font-weight:500;font-size:23px;margin:56px 0 0;letter-spacing:-.01em}
.lg .ways{margin-top:36px}
.lg .ways .step::before{content:counter(s,upper-alpha);background:var(--ink);color:var(--bg)}
.lg .menu-note{margin-top:26px;color:var(--text2);font-size:14.5px}
.lg .term{margin-top:30px;background:var(--term);color:var(--term-ink);border:1px solid var(--line-h);border-radius:var(--r);overflow:hidden;font-size:14px}
.lg .term .tb{display:flex;gap:6px;padding:10px 14px;border-bottom:1px solid #2b2d32;background:#1a1c20}
.lg .term .tb i{width:10px;height:10px;border-radius:50%;background:#363940}
.lg .term pre{margin:0;padding:18px;min-height:210px;white-space:pre-wrap;font-family:var(--lg-mono);font-size:14.5px;line-height:1.55;background:none;color:inherit}
.lg .term .g{color:#34c98b}.lg .term .b{color:#6f9cff}.lg .term .m{color:#8a8d94}
.lg .term .caret{display:inline-block;width:8px;height:15px;background:#6f9cff;vertical-align:-2px;animation:lgblink 1s steps(1) infinite}
.lg .platforms{display:flex;flex-wrap:wrap;gap:8px;margin-top:18px}
.lg .platforms span{border:1px solid var(--line-h);border-radius:99px;padding:3px 12px;font-size:13px;background:var(--surface);color:var(--text2)}

/* call to action */
.lg .cta-band{background:var(--accent);color:var(--lg-accent-fg);text-align:center;padding:68px 0}
.lg .cta-band h2{font-weight:500;font-size:clamp(28px,4vw,42px);letter-spacing:-.02em;margin-bottom:10px}
.lg .cta-band p{opacity:.9;margin-bottom:24px}
.lg .cta-band .btn{border-color:transparent;background:var(--surface);color:var(--ink)}
.lg .cta-band .btn:hover{background:var(--bg2)}
.lg .cta-row{display:flex;gap:12px;justify-content:center;flex-wrap:wrap}

@media (max-width:900px){
  .lg .hero-grid,.lg .spot{grid-template-columns:1fr}
  .lg .spot.rev>:first-child{order:0}
  .lg .live{max-width:520px}
  .lg .fgrid{grid-template-columns:1fr 1fr}
  .lg .dgrid{grid-template-columns:1fr 1fr}
  .lg .stats-grid{grid-template-columns:1fr 1fr}.lg .stat:nth-child(3){border-left:0}.lg .stat:nth-child(n+3){border-top:1px solid var(--line)}
  .lg .steps,.lg .points{grid-template-columns:1fr}
}
@media (max-width:640px){
  .lg .fgrid,.lg .dgrid{grid-template-columns:1fr}
  .lg .sec{padding:56px 0}
  .lg .phones img{width:calc(33.3% - 8px)}
}
@media (prefers-reduced-motion:reduce){
  .lg.js .reveal{opacity:1;transform:none}
}
</style>

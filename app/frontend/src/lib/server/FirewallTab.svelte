<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount, untrack } from 'svelte';
  import { ApiError, serverApi2, type ApplyWarning, type FirewallDraft, type FirewallInfo, type FwChain, type FwSet, type ServerDetail } from '../api';
  import CustomSelect from '../CustomSelect.svelte';
  import { confirmAsk } from '../dialogs.svelte';
  import { errorText } from '../errors';
  import { buildRule, normalizeRule, type ListRef, type RuleAction, type RuleProto } from '../fw-rule';
  import { canLog, formFromRule, isLogged, isSystemRule, parseRule, setLogged, stripLog } from '../fw-view';
  import Icon from '../Icon.svelte';
  import { t, i18n } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import FwLogModal from './FwLogModal.svelte';
  import FwPorts from './FwPorts.svelte';
  import FwSetsModal from './FwSetsModal.svelte';
  import PendingBanner from './PendingBanner.svelte';
  import SourceInput from './SourceInput.svelte';

  type ChainName = FwChain['name'];
  type Policy = FwChain['policy'];
  type RuleRow = { chain: ChainName; index: number; text: string; last: number };
  /** The rule of the dialog: a new one (index null) or one of a chain, as fields of the form or as a line of nft. */
  type Editing = {
    from: ChainName; index: number | null; original: string; chain: ChainName; raw: boolean; plain: boolean; rawText: string; log: boolean;
    action: RuleAction; proto: RuleProto; port: string; source: string; comment: string; error: string;
  };
  const CHAINS: ChainName[] = ['input', 'forward', 'output'];

  let { s }: { s: ServerDetail } = $props();
  const sid = $derived(s.id);

  let info = $state<FirewallInfo | null>(null);
  let loadFailed = $state(false);
  let connLost = $state(false);
  // the local draft: null means "no draft", the view mirrors the live rules
  let draft = $state<FirewallDraft | null>(null);
  let dirty = $state(false);
  let saving = $state(false);
  let saveError = $state('');
  let applying = $state(false);
  let draftError = $state('');
  let note = $state<{ text: string; bad: boolean } | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;
  let saveTimer: ReturnType<typeof setTimeout> | undefined;
  let saveSeq = 0;
  let lastPending: string | null = null;
  let confirmed: string | null = null;

  let rule = $state<Editing | null>(null);
  let addBusy = $state(false);
  let rulesetOpen = $state(false);
  let portsOpen = $state(false);
  let diffOpen = $state(false);
  let portsMeta = $state<{ n: number; norule: number; bare: string } | null>(null);
  /** The chains that are folded. */
  let folded = $state<Partial<Record<ChainName, boolean>>>({});
  let setsOpen = $state(false);
  let logOpen = $state(false);
  let logBadge = $state<number | null>(null);

  const pending = $derived(info?.pending ?? null);
  const nf = $derived(i18n.locale === 'ru' ? 'ru-RU' : 'en-US');
  const visible = <T extends { text: string }>(rules: T[]): T[] => rules.filter((r) => !isSystemRule(r.text));
  const copySets = (sets: FwSet[] | undefined): FwSet[] => (sets ?? []).map((x) => ({ name: x.name, family: x.family, elements: [...x.elements] }));
  const fromInfo = (chains: FwChain[], sets: FwSet[] | undefined): FirewallDraft => ({
    sets: copySets(sets),
    chains: CHAINS.map((name) => {
      const c = chains.find((x) => x.name === name);
      return { name, policy: c?.policy ?? 'accept', rules: visible(c?.rules ?? []).map((r) => ({ text: r.text })) };
    }),
  });
  const copyDraft = (src: FirewallDraft): FirewallDraft => ({ sets: copySets(src.sets ?? info?.sets), chains: src.chains.map((c) => ({ name: c.name, policy: c.policy, rules: visible(c.rules).map((r) => ({ text: r.text })) })) });
  const base = (): FirewallDraft => draft ?? fromInfo(info?.chains ?? [], info?.sets);
  const mapChain = (d: FirewallDraft, name: ChainName, fn: (c: FirewallDraft['chains'][number]) => FirewallDraft['chains'][number]): FirewallDraft => ({ ...d, chains: d.chains.map((c) => (c.name === name ? fn(c) : c)) });

  const shown = $derived<FirewallDraft | null>(info ? (draft ?? fromInfo(info.chains, info.sets)) : null);
  const shownSets = $derived<FwSet[]>(shown?.sets ?? []);
  const refs = $derived<ListRef[]>(shownSets.map((x) => ({ name: x.name, family: x.family })));
  const allRows = $derived<RuleRow[]>((shown?.chains ?? []).flatMap((c) => c.rules.map((r, index) => ({ chain: c.name, index, text: r.text, last: c.rules.length - 1 }))));
  const rowsOf = (name: ChainName | 'all'): RuleRow[] => (name === 'all' ? allRows : allRows.filter((r) => r.chain === name));
  const allRuleTexts = $derived(allRows.map((r) => r.text));
  const loggedCount = $derived(allRows.filter((r) => parseRule(r.text).logged).length);
  const known = $derived(allRows.map((r) => ({ chain: r.chain, index: r.index, text: r.text })));

  type Change = { key: string; vars: Record<string, string> };
  const changes = $derived.by<Change[]>(() => {
    if (!draft || !info) return [];
    const out: Change[] = [];
    for (const name of CHAINS) {
      const before = info.chains.find((c) => c.name === name);
      const after = draft.chains.find((c) => c.name === name);
      if (!after) continue;
      const bp = before?.policy ?? after.policy;
      if (bp !== after.policy) out.push({ key: 'fw.change.policy', vars: { chain: name, from: bp, to: after.policy } });
      const was = visible(before?.rules ?? []).map((r) => r.text);
      const next = after.rules.map((r) => r.text);
      const added = next.filter((x) => !was.includes(x));
      const removed = was.filter((x) => !next.includes(x));
      for (const rule of added) out.push({ key: 'fw.change.added', vars: { chain: name, rule } });
      for (const rule of removed) out.push({ key: 'fw.change.removed', vars: { chain: name, rule } });
      if (!added.length && !removed.length && was.join('\n') !== next.join('\n')) out.push({ key: 'fw.change.order', vars: { chain: name } });
    }
    const wasSets = info.sets ?? [];
    const nowSets = draft.sets ?? wasSets;
    for (const set of nowSets) {
      const b = wasSets.find((x) => x.name === set.name);
      if (!b) {
        out.push({ key: 'fw.change.setAdded', vars: { name: set.name } });
        continue;
      }
      const a = set.elements.filter((e) => !b.elements.includes(e)).length;
      const r = b.elements.filter((e) => !set.elements.includes(e)).length;
      if (a || r) out.push({ key: 'fw.change.setChanged', vars: { name: set.name, added: String(a), removed: String(r) } });
    }
    for (const set of wasSets) if (!nowSets.some((x) => x.name === set.name)) out.push({ key: 'fw.change.setRemoved', vars: { name: set.name } });
    return out;
  });

  function say(text: string, bad = false): void {
    note = { text, bad };
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), bad ? 8000 : 4000);
  }

  async function load(): Promise<void> {
    const seqAtStart = saveSeq;
    try {
      const next = await serverApi2.firewall(sid);
      info = next;
      loadFailed = false;
      connLost = false;
      if (next.pending) lastPending = next.pending.id;
      else if (lastPending !== null) {
        say(t(confirmed === lastPending ? 'fw.toast.confirmed' : 'fw.toast.rolledBack'));
        lastPending = confirmed = null;
      }
      // unsaved local edits are never overwritten
      if (!dirty && !saving && seqAtStart === saveSeq) draft = next.draft ? copyDraft(next.draft) : null;
    } catch (e) {
      connLost = e instanceof ApiError && e.status === 0;
      loadFailed = true;
    }
  }
  onMount(() => {
    void load();
    const i = visibleInterval(() => void load(), 3000);
    return () => {
      clearInterval(i);
      clearTimeout(saveTimer);
      // keep unsaved edits when the tab is left
      untrack(() => {
        if (dirty && draft) void serverApi2.firewallSaveDraft(sid, draft).catch(() => undefined);
      });
    };
  });

  // the counter on the closed "Ports" block, and the badge of the journal
  $effect(() => {
    if (info?.available !== true || untrack(() => portsOpen)) return;
    let active = true;
    void serverApi2.firewallPorts(sid).then((res) => {
      if (!active || !res.available) return;
      const bare = res.listeners.filter((l) => l.firewall === 'open');
      portsMeta = { n: res.listeners.length, norule: bare.length, bare: [...new Set(bare.map((l) => String(l.port)))].slice(0, 4).join(', ') };
    }).catch(() => undefined);
    return () => (active = false);
  });
  async function loadBadge(): Promise<void> {
    try {
      const res = await serverApi2.firewallLog(sid);
      const from = Date.now() / 1000 - 3600;
      logBadge = res.events.filter((e) => e.time >= from && e.action !== 'accept').length;
    } catch {
      // the badge is optional
    }
  }
  $effect(() => {
    if (loggedCount === 0 || logOpen) {
      if (loggedCount === 0) logBadge = null;
      return;
    }
    void loadBadge();
    const i = visibleInterval(() => void loadBadge(), 60_000);
    return () => clearInterval(i);
  });

  // ---- editing and saving the draft ----
  function commit(next: FirewallDraft): void {
    draft = next;
    dirty = true;
    draftError = '';
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => void save(), 500);
  }
  async function save(): Promise<void> {
    clearTimeout(saveTimer);
    const snapshot = draft;
    if (!snapshot) return;
    saving = true;
    try {
      await serverApi2.firewallSaveDraft(sid, snapshot);
      if (draft === snapshot) dirty = false;
      saveError = '';
    } catch (e) {
      saveError = errorText(e);
    } finally {
      saving = false;
      saveSeq++;
    }
  }
  const setPolicy = (name: ChainName, policy: Policy): void => commit(mapChain(base(), name, (c) => ({ ...c, policy })));
  const removeRule = (name: ChainName, index: number): void => commit(mapChain(base(), name, (c) => ({ ...c, rules: c.rules.filter((_, i) => i !== index) })));
  function moveRule(name: ChainName, index: number, delta: -1 | 1): void {
    commit(mapChain(base(), name, (c) => {
      const to = index + delta;
      if (to < 0 || to >= c.rules.length) return c;
      const rules = [...c.rules];
      [rules[index], rules[to]] = [rules[to], rules[index]];
      return { ...c, rules };
    }));
  }
  /** Checks the rule against the server draft and appends it to a chain; returns an error text or ''. */
  async function appendRule(name: ChainName, text: string): Promise<string> {
    if (isSystemRule(text)) return t('fw.add.systemRule');
    const next = mapChain(base(), name, (c) => ({ ...c, rules: [...c.rules, { text }] }));
    addBusy = true;
    try {
      const res = await serverApi2.firewallValidate(sid, next);
      if (!res.ok) return res.error || t('fw.add.invalid');
      commit(next);
      return '';
    } catch (e) {
      return errorText(e);
    } finally {
      addBusy = false;
    }
  }
  const EMPTY = { action: 'accept' as RuleAction, proto: 'tcp' as RuleProto, port: '', source: '', comment: '' };
  function newRule(chain: ChainName): void {
    rule = { ...EMPTY, from: chain, chain, index: null, original: '', raw: false, plain: true, rawText: '', log: false, error: '' };
  }
  function openRule(row: RuleRow): void {
    const form = formFromRule(row.text, (f) => buildRule(f, refs));
    rule = { ...(form ?? EMPTY), from: row.chain, chain: row.chain, index: row.index, original: row.text, raw: !form, plain: !!form, rawText: stripLog(row.text), log: isLogged(row.text), error: '' };
  }
  /** Puts the rule of the dialog into the draft, once the server has checked that nft takes it. */
  async function saveRule(): Promise<void> {
    const d = rule;
    if (!d || addBusy) return;
    let text = normalizeRule(d.rawText);
    if (!d.raw) {
      const built = buildRule({ proto: d.proto, port: d.port, source: d.source, action: d.action, comment: d.comment }, refs);
      if (!built.ok) return void (d.error = t(built.error));
      text = built.text;
    }
    if (!text) return;
    if (isSystemRule(text)) return void (d.error = t('fw.add.systemRule'));
    if (canLog(text)) text = setLogged(text, d.chain, d.log);
    let next = base();
    if (d.index !== null) {
      // the live rules are read again every few seconds: the rule is found by its text, not by where it stood
      const rules = next.chains.find((c) => c.name === d.from)?.rules ?? [];
      const at = rules[d.index]?.text === d.original ? d.index : rules.findIndex((r) => r.text === d.original);
      if (at < 0) return void (d.error = t('fw.rule.changed'));
      next = mapChain(next, d.from, (c) => ({ ...c, rules: d.chain === d.from ? c.rules.map((r, i) => (i === at ? { text } : r)) : c.rules.filter((_, i) => i !== at) }));
    }
    if (d.index === null || d.chain !== d.from) next = mapChain(next, d.chain, (c) => ({ ...c, rules: [...c.rules, { text }] }));
    addBusy = true;
    try {
      const res = await serverApi2.firewallValidate(sid, next);
      if (!res.ok) return void (d.error = res.error || t('fw.add.invalid'));
      commit(next);
      folded[d.chain] = false;
      rule = null;
    } catch (e) {
      d.error = errorText(e);
    } finally {
      addBusy = false;
    }
  }
  function deleteRule(): void {
    const d = rule;
    if (!d || d.index === null) return;
    const rules = base().chains.find((c) => c.name === d.from)?.rules ?? [];
    const at = rules[d.index]?.text === d.original ? d.index : rules.findIndex((r) => r.text === d.original);
    if (at >= 0) removeRule(d.from, at);
    rule = null;
  }
  const changeSets = (next: FwSet[]): void => commit({ ...base(), sets: next });
  async function addInputRules(texts: string[]): Promise<string | null> {
    for (const text of texts) {
      const err = await appendRule('input', text);
      if (err) return err;
    }
    folded.input = false;
    return null;
  }
  const toggleLog = (chain: ChainName, index: number, on: boolean): void =>
    commit(mapChain(base(), chain, (c) => ({ ...c, rules: c.rules.map((r, i) => (i === index ? { text: setLogged(r.text, chain, on) } : r)) })));
  function logDrops(): void {
    let next = base();
    for (const c of next.chains) c.rules.forEach((r, i) => {
      if (/\b(drop|reject)\b/.test(r.text) && canLog(r.text)) next = mapChain(next, c.name, (x) => ({ ...x, rules: x.rules.map((y, j) => (j === i ? { text: setLogged(y.text, c.name, true) } : y)) }));
    });
    commit(next);
  }
  function addToList(list: string, ip: string): string | null {
    const set = shownSets.find((x) => x.name === list);
    if (!set) return t('fw.log.noList');
    if ((ip.includes(':') ? 'ipv6' : 'ipv4') !== set.family) return t('fw.log.wrongFamily', { list });
    if (!set.elements.includes(ip)) changeSets(shownSets.map((x) => (x.name === list ? { ...x, elements: [...x.elements, ip] } : x)));
    return null;
  }
  /** A rule that drops the address goes first in input (the draft is applied as usual). */
  async function blockAddress(ip: string): Promise<string | null> {
    const built = buildRule({ proto: 'any', port: '', source: ip, action: 'drop', comment: '' }, refs);
    if (!built.ok) return t(built.error);
    const next = mapChain(base(), 'input', (c) => ({ ...c, rules: [{ text: built.text }, ...c.rules] }));
    try {
      const res = await serverApi2.firewallValidate(sid, next);
      if (!res.ok) return res.error || t('fw.add.invalid');
    } catch (e) {
      return errorText(e);
    }
    commit(next);
    return null;
  }
  async function resetDraft(): Promise<void> {
    clearTimeout(saveTimer);
    draftError = '';
    try {
      await serverApi2.firewallResetDraft(sid);
      draft = null;
      dirty = false;
      saveError = '';
      await load();
    } catch (e) {
      draftError = errorText(e);
    }
  }

  // ---- apply: warnings, then the countdown ----
  async function apply(confirm: boolean): Promise<void> {
    applying = true;
    draftError = '';
    try {
      if (dirty) await save();
      if (dirty) {
        draftError = saveError || t('fw.error.unknown');
        return;
      }
      await serverApi2.firewallApply(sid, confirm);
      draft = null;
      dirty = false;
      await load();
    } catch (e) {
      const w = e instanceof ApiError && e.status === 409 ? ((e.body as { warnings?: ApplyWarning[] } | null)?.warnings ?? []) : [];
      if (w.length > 0) {
        applying = false;
        const ok = await confirmAsk({ title: t('fw.warn.title'), text: `${t('fw.warn.explain')}\n\n${w.map((x) => `• ${x.message}`).join('\n')}`, ok: t('fw.warn.apply'), cancel: t('fw.warn.cancel'), danger: true });
        if (ok) await apply(true);
        return;
      }
      draftError = errorText(e);
    } finally {
      applying = false;
    }
  }

  function fmtBytes(n: number): string {
    const units = ['b', 'kb', 'mb', 'gb', 'tb'];
    let v = n;
    let i = 0;
    while (v >= 1024 && i < units.length - 1) {
      v /= 1024;
      i++;
    }
    return `${v.toLocaleString(nf, { maximumFractionDigits: i === 0 ? 0 : 1 })} ${t('fw.unit.' + units[i])}`;
  }
  const live = (chain: ChainName, text: string) => info?.chains.find((c) => c.name === chain)?.rules.find((r) => r.text === text);
  const protoOptions = $derived([{ v: 'tcp', t: 'TCP' }, { v: 'udp', t: 'UDP' }, { v: 'icmp', t: 'ICMP' }, { v: 'any', t: t('fw.add.protoAny') }]);
  const actionOptions = $derived([{ v: 'accept', t: t('fw.act.accept') }, { v: 'drop', t: t('fw.act.drop') }, { v: 'reject', t: t('fw.act.reject') }]);
  const chainOptions = CHAINS.map((c) => ({ v: c, t: c }));
</script>

{#if loadFailed && !info}<div class="err">{t('fw.loadError')}</div>{:else if !info}<p class="dim">{t('dash.loading')}</p>{:else}
  <div class="fw-page">
    {#if note}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}
    {#if !info.available}<div class="banner">{t('fw.notAvailable')}</div>{/if}
    {#if info.ufw_active}<div class="banner">{t('fw.ufwWarning')}</div>{/if}
    {#if pending}<PendingBanner serverId={sid} {pending} lost={connLost} onconfirmed={(id) => (confirmed = id)} onchanged={load} />{/if}

    {#if draft}
      <div class="draft-bar">
        <Icon name="pencil" size={14} /><span>{t('fw.draft.count', { n: changes.length })}</span>
        {#if saving}<span class="dim">{t('fw.draft.saving')}</span>{/if}
        <span class="grow"></span>
        <button class="btn sm ghost" type="button" onclick={() => (diffOpen = true)}>{t('net.draft.show')}</button>
        <button class="btn sm" type="button" disabled={applying} onclick={resetDraft}>{t('fw.draft.reset')}</button>
        <button class="btn sm primary" type="button" disabled={applying || pending !== null} onclick={() => apply(false)}>{t('fw.draft.apply')}</button>
      </div>
      {#if saveError || draftError}<div class="err" role="alert">{draftError || saveError}</div>{/if}
    {/if}

    {#if info.available}
      <div class="fw-cols">
        <div class="fw-main panel flush">
          {#each shown?.chains ?? [] as chain (chain.name)}
            {@const rows = rowsOf(chain.name)}
            <div class="chain-block">
              <div class="chain-h">
                <button class="btn xs icon" type="button" aria-label={chain.name} aria-expanded={!folded[chain.name]} onclick={() => (folded[chain.name] = !folded[chain.name])}><Icon name={folded[chain.name] ? 'chevron-right' : 'chevron-down'} size={14} /></button>
                <b>{chain.name}</b><span class="dim">{t('fw.chain.count', { n: rows.length })}</span>
                <span class="grow"></span>
                <span class="dim">{t('fw.chain.policyLabel')}</span><CustomSelect small value={chain.policy} options={[{ v: 'accept', t: 'accept' }, { v: 'drop', t: 'drop' }]} onchange={(v) => setPolicy(chain.name, v as Policy)} />
                <button class="btn sm" type="button" onclick={() => newRule(chain.name)}><Icon name="plus" size={13} />{t('fw.rule.one')}</button>
              </div>
              {#if !folded[chain.name]}
                <table class="tbl rows">
                  <colgroup><col style="width:104px" /><col style="width:116px" /><col style="width:160px" /><col /><col style="width:52px" /><col class="chains-col-packets" style="width:84px" /><col style="width:100px" /></colgroup>
                  <tbody>
                    {#each rows as row (row.index + ':' + row.text)}
                      {@const v = parseRule(row.text)}{@const lv = live(row.chain, row.text)}
                      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
                      <tr data-row tabindex="0" title={row.text} onclick={() => openRule(row)} onkeydown={(e) => e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), openRule(row))}>
                        <td><span class="act {v.action}">{t(`fw.act.${v.action}`)}</span></td>
                        <td class="mono">{[v.proto === 'ICMPV6' ? 'ICMPv6' : v.proto, v.port].filter(Boolean).join(' ') || t('fw.any')}</td>
                        <td class="mono" class:dim={!v.source}>{v.source || (v.iface ? t('fw.iface', { name: v.iface }) : t('fw.any'))}</td>
                        <td class="dim">{v.comment}{#if v.extra} <span class="mono">{v.extra}</span>{/if}</td>
                        <td><button class="rule-sw" type="button" aria-pressed={v.logged} disabled={!canLog(row.text)} aria-label={t('fw.log.toggle')} title={t('fw.log.toggle')} onclick={(e) => { e.stopPropagation(); toggleLog(row.chain, row.index, !v.logged); }}></button></td>
                        <td class="mono dim chains-col-packets" title={lv?.bytes === undefined ? '' : fmtBytes(lv.bytes)}>{lv?.packets?.toLocaleString(nf) ?? '—'}</td>
                        <td class="end"><span class="hov">
                          <button class="btn flat icon sm" type="button" title={t('fw.rule.up')} aria-label={t('fw.rule.up')} disabled={row.index === 0} onclick={(e) => { e.stopPropagation(); moveRule(row.chain, row.index, -1); }}><Icon name="arrow-up" size={13} /></button>
                          <button class="btn flat icon sm" type="button" title={t('fw.rule.down')} aria-label={t('fw.rule.down')} disabled={row.index === row.last} onclick={(e) => { e.stopPropagation(); moveRule(row.chain, row.index, 1); }}><Icon name="arrow-down" size={13} /></button>
                          <button class="btn flat icon sm danger" type="button" title={t('fw.rule.delete')} aria-label={t('fw.rule.delete')} onclick={(e) => { e.stopPropagation(); removeRule(row.chain, row.index); }}><Icon name="x" size={13} /></button></span></td>
                      </tr>
                    {:else}<tr><td colspan="7" class="dim">{t('fw.chain.empty')}</td></tr>{/each}
                  </tbody>
                </table>
              {/if}
            </div>
          {/each}
        </div>
        <div class="fw-side">
          <button class="ptile" type="button" onclick={() => (portsOpen = true)}>
            <span class="ptile-h"><Icon name="plug" size={14} />{t('fw.card.ports')}</span>
            <span class="ptile-v">{portsMeta?.n ?? '—'}</span>
            <span class="ptile-s">{#if portsMeta && portsMeta.norule > 0}<span class="state"><span class="dot crit"></span>{t('fw.tile.bare', { n: portsMeta.norule, ports: portsMeta.bare })}</span>{:else if portsMeta}{t('fw.tile.covered')}{/if}</span>
          </button>
          <button class="ptile" type="button" onclick={() => (logOpen = true)}>
            <span class="ptile-h"><Icon name="scroll-text" size={14} />{t('fw.log.open')}</span>
            <span class="ptile-v">{loggedCount > 0 ? (logBadge ?? '—') : '—'}</span>
            <span class="ptile-s">{loggedCount > 0 ? t('fw.tile.hour') : t('fw.tile.noLog')}</span>
          </button>
          <button class="ptile" type="button" onclick={() => (setsOpen = true)}>
            <span class="ptile-h"><Icon name="list-checks" size={14} />{t('fw.sets.open')}</span>
            <span class="ptile-v">{shownSets.length}</span>
            <span class="ptile-s mono">{shownSets.slice(0, 3).map((x) => `@${x.name} ${x.elements.length}`).join(' · ')}</span>
          </button>
          <button class="ptile" type="button" onclick={() => (rulesetOpen = true)}>
            <span class="ptile-h"><Icon name="file-code" size={14} />nftables</span>
            <span class="ptile-s">{t('fw.tile.ruleset')}</span>
          </button>
        </div>
      </div>
      <p class="dim">{t('fw.chain.established')}</p>
    {/if}
  </div>

  {#if rule}
    <Modal title={rule.index === null ? t('fw.add.title') : t('fw.rule.title')} onclose={() => (rule = null)}>
      <div class="three">
        <div class="fl"><span>{t('fw.add.chain')}</span><CustomSelect value={rule.chain} options={chainOptions} onchange={(v) => rule && (rule.chain = v as ChainName)} /></div>
        {#if !rule.raw}
          <div class="fl"><span>{t('fw.add.action')}</span><CustomSelect value={rule.action} options={actionOptions} onchange={(v) => rule && (rule.action = v as RuleAction)} /></div>
          <div class="fl"><span>{t('fw.add.proto')}</span><CustomSelect value={rule.proto} options={protoOptions} onchange={(v) => rule && (rule.proto = v as RuleProto)} /></div>
        {/if}
      </div>
      {#if !rule.raw}
        <div class="two">
          <label class="fl"><span>{t('fw.add.port')}</span><span class="field"><input class="mono" inputmode="numeric" autocomplete="off" spellcheck="false" bind:value={rule.port} oninput={() => rule && (rule.error = '')} /></span></label>
          <div class="fl"><span>{t('fw.add.source')}</span><SourceInput lists={shownSets} ariaLabel={t('fw.add.source')} bind:value={rule.source} oninput={() => rule && (rule.error = '')} /></div>
        </div>
        <label class="fl"><span>{t('fw.add.comment')}</span><span class="field"><input autocomplete="off" bind:value={rule.comment} oninput={() => rule && (rule.error = '')} /></span></label>
      {:else}
        {#if rule.index !== null && !rule.plain}<p class="dim">{t('fw.rule.rawOnly')}</p>{/if}
        <textarea class="ta" rows="3" spellcheck="false" placeholder={t('fw.add.rawPlaceholder')} aria-label={t('fw.add.rawToggle')} bind:value={rule.rawText} oninput={() => rule && (rule.error = '')}></textarea>
      {/if}
      <label class="ck"><input type="checkbox" bind:checked={rule.log} /><span>{t('fw.log.toggle')}</span></label>
      {#if rule.index === null}<button class="btn sm ghost" type="button" style="justify-self:start" aria-pressed={rule.raw} onclick={() => rule && (rule.raw = !rule.raw)}>{t('fw.add.rawToggle')}</button>
      {:else}<div class="d-sec"><h5>{t('fw.rule.nft')}</h5><div class="d-code">{rule.original}</div></div>{/if}
      {#if rule.error}<div class="err" role="alert">{rule.error}</div>{/if}
      {#snippet foot()}
        {#if rule?.index !== null}<button class="btn danger" type="button" onclick={deleteRule}><Icon name="trash-2" size={14} />{t('fw.rule.delete')}</button>{/if}
        <span class="spacer"></span>
        <button class="btn" type="button" onclick={() => (rule = null)}>{t('common.cancel')}</button>
        <button class="btn primary" type="button" disabled={addBusy || (!!rule?.raw && !rule.rawText.trim())} onclick={() => void saveRule()}>{addBusy ? t('fw.add.checking') : t('fw.rule.toDraft')}</button>
      {/snippet}
    </Modal>
  {/if}
  {#if diffOpen && draft}
    <Modal title={t('fw.draft.title')} onclose={() => (diffOpen = false)}>
      <p class="dim">{t('fw.draft.hint')}</p>
      {#if changes.length}<ul class="changes mono">{#each changes as c, i (i)}<li>{t(c.key, c.vars)}</li>{/each}</ul>{/if}
      {#snippet foot()}
        <span class="spacer"></span>
        <button class="btn" type="button" onclick={() => (diffOpen = false)}>{t('common.close')}</button>
        <button class="btn primary" type="button" disabled={applying || pending !== null} onclick={() => { diffOpen = false; void apply(false); }}>{t('fw.draft.apply')}</button>
      {/snippet}
    </Modal>
  {/if}
  {#if portsOpen}
    <Modal title={t('fw.card.ports')} wide onclose={() => (portsOpen = false)}>
      <FwPorts serverId={sid} lists={shownSets} onrules={addInputRules} onsummary={(n, norule) => (portsMeta = { n, norule, bare: portsMeta?.bare ?? '' })} />
      {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (portsOpen = false)}>{t('common.close')}</button>{/snippet}
    </Modal>
  {/if}
  {#if rulesetOpen && info}
    <Modal title={t('fw.ruleset.title')} wide onclose={() => (rulesetOpen = false)}>
      <pre class="pv">{info.ruleset}</pre>
      {#if info.other_tables.length}<p class="dim">{t('fw.otherTables', { tables: info.other_tables.join(', ') })}</p>{/if}
      {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (rulesetOpen = false)}>{t('common.close')}</button>{/snippet}
    </Modal>
  {/if}
  {#if setsOpen}<FwSetsModal sets={shownSets} rules={allRuleTexts} onchange={changeSets} onclose={() => (setsOpen = false)} />{/if}
  {#if logOpen}<FwLogModal serverId={sid} rules={known} sets={shownSets} onToggle={toggleLog} onToggleDrops={logDrops} onAddToList={addToList} onBlock={blockAddress} onOpenRule={(c) => { folded[c] = false; logOpen = false; }} onclose={() => (logOpen = false)} />{/if}
{/if}

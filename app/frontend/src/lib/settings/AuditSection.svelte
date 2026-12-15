<script lang="ts">
  import SetHead from './SetHead.svelte';
  import { onMount } from 'svelte';
  import { api, type AuditItem } from '../api';
  import CustomSelect from '../CustomSelect.svelte';
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import SearchField from '../SearchField.svelte';
  import { ACTION_GROUPS, KNOWN_ACTIONS, RESULT_OPTIONS } from './audit-actions';
  import { auditGroupKey, auditKind, auditLines } from './audit-view';

  const PAGE_SIZE = 100;
  const REFRESH_MS = 15_000;
  const TEXT_DEBOUNCE_MS = 400;

  // Filter controls (what the person sees) and the applied text filters (what requests use).
  let result = $state('');
  let group = $state('');
  let search = $state('');
  let actor = $state('');
  let appliedSearch = $state('');
  let appliedActor = $state('');

  let items = $state<AuditItem[]>([]);
  let nextBefore = $state(0);
  // Pages loaded since the last reset; the automatic refresh only runs while this is 1.
  let pages = $state(0);
  let loading = $state(false);
  let loaded = $state(false);
  let failed = $state(false);
  // Expanded rows are keyed by audit id, so they survive refreshes and appended pages.
  let expanded = $state<Partial<Record<number, boolean>>>({});

  // Only the newest request may update state, so stale answers are ignored.
  let requestSeq = 0;
  let textTimer: ReturnType<typeof setTimeout> | undefined;

  async function load(reset: boolean): Promise<void> {
    if (!reset && nextBefore <= 0) return;
    const id = ++requestSeq;
    loading = true;
    try {
      const page = await api.audit({ before: reset ? 0 : nextBefore, limit: PAGE_SIZE, action: group, actor: appliedActor, result, q: appliedSearch });
      if (id !== requestSeq) return;
      items = reset ? page.items : [...items, ...page.items];
      nextBefore = page.next_before;
      pages = reset ? 1 : pages + 1;
      failed = false;
    } catch {
      if (id === requestSeq) failed = true;
    } finally {
      if (id === requestSeq) {
        loading = false;
        loaded = true;
      }
    }
  }
  function onTextInput(): void {
    clearTimeout(textTimer);
    textTimer = setTimeout(() => {
      appliedSearch = search.trim();
      appliedActor = actor.trim();
      void load(true);
    }, TEXT_DEBOUNCE_MS);
  }
  // the search field also clears with its cross: the text is watched, not the key presses
  let first = true;
  $effect(() => {
    void search;
    if (first) {
      first = false;
      return;
    }
    onTextInput();
  });
  onMount(() => {
    void load(true);
    const timer = setInterval(() => {
      // refresh page 1 only, and only if nothing is in flight; the older rows loaded are never dropped
      if (pages === 1 && !loading) void load(true);
    }, REFRESH_MS);
    return () => {
      clearInterval(timer);
      clearTimeout(textTimer);
      requestSeq++;
    };
  });

  const resultOptions = $derived(RESULT_OPTIONS.map((o) => ({ v: o.value, t: t(o.key) })));
  const groupOptions = $derived(ACTION_GROUPS.map((o) => ({ v: o.value, t: t(o.key) })));
  const locale = $derived(i18n.locale === 'en' ? 'en-GB' : 'ru-RU');
  const clock = (ts: number): string => new Date(ts * 1000).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  const day = (ts: number): string => new Date(ts * 1000).toLocaleDateString(locale, { year: 'numeric', month: '2-digit', day: '2-digit' });
  const actionLines = (a: string): { badge: string; note: string } => {
    if (!KNOWN_ACTIONS.has(a)) return { badge: a, note: '' };
    const group = auditGroupKey(a, ACTION_GROUPS);
    return auditLines(t(`st.audit.action.${a}`), group ? t(group) : '');
  };
  /** A kind of object the application has no name for is shown as the server gives it. */
  const targetText = (type: string): string => {
    const key = `st.audit.target.${type}`;
    const text = t(key);
    return text === key ? type : text;
  };
  // the three kinds of a refusal are one word, as in the filter; which one it was is in the hint
  const DENIED = new Set(['bad_key', 'locked', 'rate_limited']);
  const resultTone = (r: string): string => (r === 'ok' ? 'b-ok' : r === 'failed' ? 'b-crit' : 'b-warn');
  const resultText = (r: string): string => (r === 'ok' ? t('st.audit.result.ok') : r === 'failed' ? t('st.audit.result.failed') : DENIED.has(r) ? t('st.audit.result.denied') : r);
</script>

<div class="set-sec wide audit sp-fill">
  <SetHead title={t('st.settings.section.audit')} lead={t('st.settings.lead.audit')}>
    <button class="btn" type="button" disabled={loading} onclick={() => void load(true)}><Icon name="refresh-cw" size={14} />{t('st.audit.refresh')}</button>
  </SetHead>
  <div class="tools">
    <SearchField placeholder={t('st.audit.filter.searchPlaceholder')} bind:value={search} spellcheck={false} />
    <span class="field"><Icon name="user" size={14} /><input placeholder={t('st.audit.filter.actorPlaceholder')} aria-label={t('st.audit.filter.actor')} bind:value={actor} oninput={onTextInput} /></span>
    <div class="seg" role="radiogroup" aria-label={t('st.audit.filter.result')}>{#each resultOptions.filter((o, i, all) => all.findIndex((x) => x.t === o.t) === i) as o (o.v)}<button type="button" role="radio" aria-checked={result === o.v} class:on={result === o.v} onclick={() => { result = o.v; void load(true); }}>{o.t}</button>{/each}</div>
    <span class="grow"></span>
    <span class="tools-sel"><CustomSelect value={group} options={groupOptions} onchange={(v) => { group = v; void load(true); }} /></span>
  </div>

  {#if failed}<div class="err" role="alert">{t('st.audit.loadFailed')}</div>{/if}
  {#if !loaded}<p class="dim">{t('st.audit.loading')}</p>
  {:else if items.length === 0}<p class="dim">{failed ? '' : t('st.audit.empty')}</p>
  {:else}
    <div class="panel flush fill"><table class="tbl compact aud">
      <colgroup><col class="c-time" /><col class="c-who" /><col /><col /><col class="c-res" /><col class="c-more" /></colgroup>
      <thead><tr><th>{t('st.audit.col.time')}</th><th>{t('st.audit.col.actor')} · {t('st.audit.col.ip')}</th><th>{t('st.audit.col.action')}</th><th>{t('st.audit.col.target')}</th><th>{t('st.audit.col.result')}</th><th></th></tr></thead>
      <tbody>
        {#each items as it (it.id)}
          {@const what = actionLines(it.action)}
          {@const kind = auditKind(it.action)}
          {@const other = it.remote_addr && it.remote_addr !== it.client_ip ? it.remote_addr : ''}
          <tr>
            <td><div class="l1 mono">{clock(it.ts)}</div><div class="l2 mono">{day(it.ts)}</div></td>
            <td>
              <div class="l1" title={it.actor}><b>{it.actor || '—'}</b></div>
              <div class="l2 mono" title={other ? t('st.audit.remoteTitle', { addr: other }) : it.client_ip}>{other ? `${it.client_ip || '—'} · ${other}` : it.client_ip || '—'}</div>
            </td>
            <td title={what.note ? `${what.badge}: ${what.note}` : what.badge}>
              <div class="l1"><span class="badge b-mute {kind.tone ? `k-${kind.tone}` : ''}"><Icon name={kind.icon} size={12} /><span>{what.badge}</span></span></div>
              {#if what.note}<div class="l2">{what.note}</div>{/if}
            </td>
            <td title={it.target_name}>
              <div class="l1">{it.target_name || '—'}</div>
              {#if it.target_type}<div class="l2">{targetText(it.target_type)}</div>{/if}
            </td>
            <td><span class="badge {resultTone(it.result)}" title={it.result}>{resultText(it.result)}</span></td>
            <td class="r"><button class="btn icon xs" type="button" disabled={!it.details} aria-expanded={!!expanded[it.id]} aria-label={expanded[it.id] ? t('st.audit.collapse') : t('st.audit.expand')} title={expanded[it.id] ? t('st.audit.collapse') : t('st.audit.expand')} onclick={() => (expanded[it.id] = !expanded[it.id])}><Icon name={expanded[it.id] ? 'chevron-down' : 'chevron-right'} size={13} /></button></td>
          </tr>
          {#if expanded[it.id] && it.details}<tr class="det"><td colspan="6"><pre class="json mono">{JSON.stringify(it.details, null, 2)}</pre></td></tr>{/if}
        {/each}
      </tbody>
    </table></div>
  {/if}
  {#if nextBefore > 0}<div class="row end"><button class="btn" type="button" disabled={loading} onclick={() => void load(false)}>{t('st.audit.more')}</button></div>{/if}
</div>

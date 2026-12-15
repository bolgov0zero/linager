<script lang="ts">
  import SetHead from './SetHead.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetBar from './SetBar.svelte';
  import { onMount } from 'svelte';
  import { api, type ServerCard } from '../api';
  import { errorText, isUnauthorized } from '../errors';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { showToast } from '../toast';
  import { sameSet, WARN_GROUPS, WARN_KINDS, wouldCount } from './warnings-util';

  let { onauthlost }: { onauthlost: () => void } = $props();

  // Which problems of a device put it among the "Problem" ones: one setting of the server, the same on every client.
  let saved = $state<Set<string>>(new Set());
  let chosen = $state<Set<string>>(new Set());
  let loaded = $state(false);
  let error = $state('');
  let busy = $state(false);
  let cards = $state<ServerCard[]>([]);
  let agents = $state<Record<string, string>>({});
  let done = $state(false);

  const dirty = $derived(!sameSet(saved, chosen));
  const hit = $derived(cards.filter((c) => wouldCount(c, agents[c.id] ?? null, chosen)));

  function fail(e: unknown): void {
    if (isUnauthorized(e)) return onauthlost();
    error = errorText(e);
  }

  async function load(): Promise<void> {
    try {
      const w = await api.warnings();
      saved = new Set(w.kinds);
      chosen = new Set(w.kinds);
      loaded = true;
      error = '';
    } catch (e) {
      fail(e);
      return;
    }
    // the numbers under the list are optional: without them the page still works
    try {
      cards = (await api.dashboard()).items;
      const next: Record<string, string> = {};
      for (const a of (await api.updates()).agents) if (a.status === 'available' || a.status === 'unsupported') next[a.id] = a.status;
      agents = next;
    } catch {
      // keep what there is
    }
  }
  onMount(() => void load());

  function flip(id: string): void {
    done = false;
    const next = new Set(chosen);
    if (!next.delete(id)) next.add(id);
    chosen = next;
  }
  function setAll(on: boolean): void {
    done = false;
    chosen = on ? new Set(WARN_KINDS.map((k) => k.id)) : new Set();
  }

  async function save(): Promise<void> {
    busy = true;
    error = '';
    try {
      const w = await api.setWarnings(WARN_KINDS.filter((k) => chosen.has(k.id)).map((k) => k.id));
      saved = new Set(w.kinds);
      chosen = new Set(w.kinds);
      done = true;
      showToast(t('st.warn.saved'));
    } catch (e) {
      fail(e);
    } finally {
      busy = false;
    }
  }
</script>

<div class="set-sec wn">
  <SetHead title={t('st.settings.section.warnings')} lead={t('st.settings.lead.warnings')} />
  {#if error}<div class="err" role="alert">{error}</div>{/if}
  {#if !loaded}
    {#if !error}<p class="dim">{t('dash.loading')}</p>{/if}
  {:else}
    <div class="set-kpis">
      <div class="set-kpi"><small><Icon name="list-checks" size={13} />{t('st.warn.kpi.on')}</small><b>{chosen.size}<i>{t('st.warn.of', { n: '', total: WARN_KINDS.length }).replace(/^\s*/, '')}</i></b><em>{t('st.warn.kpi.on.sub')}</em></div>
      {#if cards.length > 0}<div class="set-kpi" class:warn={hit.length > 0}><small><Icon name="triangle-alert" size={13} />{t('st.warn.kpi.hit')}</small><b>{hit.length}</b><em>{t('st.warn.kpi.hit.sub', { total: cards.length })}</em></div>{/if}
      <div class="set-kpi"><small><Icon name="layers" size={13} />{t('st.warn.kpi.scope')}</small><b>{t('st.warn.kpi.all')}</b><em>{t('st.warn.kpi.scope.sub')}</em></div>
    </div>
    {#if cards.length > 0}
      <p class="wn-names">{#if hit.length === 0}{t('st.warn.nobody')}{:else}{#each hit.slice(0, 12) as c, i (c.id)}{#if i > 0}{', '}{/if}<code>{c.name}</code>{/each}{#if hit.length > 12}{', …'}{/if}{/if}</p>
    {/if}
    {#each WARN_GROUPS as g, gi (g)}
      <SetGroup title={t(`st.warn.g.${g}`)}>
        {#snippet act()}{#if gi === 0}<button class="btn sm" type="button" onclick={() => setAll(true)}>{t('st.warn.all')}</button><button class="btn sm" type="button" onclick={() => setAll(false)}>{t('st.warn.none')}</button>{/if}{/snippet}
        {#each WARN_KINDS.filter((k) => k.group === g) as k (k.id)}
          <button class="wn-row" type="button" role="checkbox" aria-checked={chosen.has(k.id)} disabled={busy} onclick={() => flip(k.id)}>
            <span class="wn-ic wn-t-{k.tone}"><Icon name={k.icon} size={17} /></span>
            <span class="tx"><b>{t(`st.warn.k.${k.id}`)}</b><small>{t(`st.warn.k.${k.id}.hint`)}</small></span>
            <span class="wn-cb"><Icon name="check" size={13} /></span>
          </button>
        {/each}
      </SetGroup>
    {/each}
    {#if dirty}
      <SetBar>
        {#if cards.length > 0}{t('st.warn.sum')} <b>{t('st.warn.of', { n: hit.length, total: cards.length })}</b>{:else}{t('st.warn.bar')}{/if}
        {#snippet actions()}
          <button class="btn" type="button" disabled={busy} onclick={() => (chosen = new Set(saved))}>{t('common.cancel')}</button>
          <button class="btn primary" type="button" disabled={busy} onclick={() => void save()}>{t('common.save')}</button>
        {/snippet}
      </SetBar>
    {/if}
  {/if}
</div>

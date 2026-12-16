<script lang="ts">
  import type { AgentUpdateRow, RolloutMode, UpdatesInfo } from '../api';
  import { shortOs } from '../status';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { APPLICABLE } from './upd-format';

  let { info, onrun, onstop }: {
    info: UpdatesInfo;
    /** Resolves true when the request was accepted. */
    onrun: (ids: string[] | 'all', mode: RolloutMode, stopOnError: boolean) => Promise<boolean>;
    /** Stops the rollout that is running. */
    onstop: () => Promise<void>;
  } = $props();

  let mode = $state<RolloutMode>('first_then_rest');
  let stopOnError = $state(true);
  /** Checkbox state by agent id. Kept apart from `info`, so refreshes never reset it. */
  let picked = $state<Record<string, boolean>>({});
  let submitting = $state(false);
  let stopping = $state(false);

  const applicable = $derived(info.agents.filter((a) => APPLICABLE.has(a.status)));
  const selectedIds = $derived(applicable.filter((a) => picked[a.id]).map((a) => a.id));
  const rolloutRunning = $derived(info.rollout?.state === 'running');
  const canAct = $derived(!rolloutRunning && !submitting);
  const allSelected = $derived(applicable.length > 0 && selectedIds.length === applicable.length);
  const needServer = $derived(Boolean(info.server.available) && info.server.available !== info.server.current);
  const modeOptions = $derived([{ v: 'all', t: t('st.upd.mode.all') }, { v: 'one_by_one', t: t('st.upd.mode.one') }, { v: 'first_then_rest', t: t('st.upd.mode.firstShort') }]);

  async function run(ids: string[] | 'all', clear: string[] = []): Promise<void> {
    submitting = true;
    const ok = await onrun(ids, mode, stopOnError);
    submitting = false;
    if (ok && clear.length > 0) {
      const next = { ...picked };
      for (const id of clear) next[id] = false;
      picked = next;
    }
  }
  async function stop(): Promise<void> {
    stopping = true;
    await onstop();
    stopping = false;
  }
  function toggleAll(on: boolean): void {
    const next = { ...picked };
    for (const a of applicable) next[a.id] = on;
    picked = next;
  }
  /** The four states a row shows: going on (updating, waiting in the queue), up to date, an error, an update to take. */
  type St = 'run' | 'ok' | 'err' | 'upd' | '';
  function stateOf(a: AgentUpdateRow): St {
    switch (a.status) {
      case 'updating':
      case 'queued':
        return 'run';
      case 'current':
        return 'ok';
      case 'available':
        return 'upd';
      case 'failed':
      case 'rollback':
      case 'unsupported':
        return 'err';
      default:
        return '';
    }
  }
  /** What the pointer says over the state: the long word of the old column, and the reason of an error. */
  function statusTitle(a: AgentUpdateRow): string {
    const word = a.status === 'current' && a.manual ? t('st.upd.ag.manual', { version: a.target ?? '' }) : t(`st.upd.ag.${a.status}`, { version: a.target ?? '' });
    return a.message ? `${word}: ${a.message}` : word;
  }
</script>

<section class="set-grp upd-agents">
  <div class="set-gh"><h4 class="gr-t">{t('st.upd.agents.title')}</h4></div>
  <div class="pf-list">
  <div class="pfr gr"><span class="gr-l"><b>{applicable.length > 0 ? t('st.upd.agents.need', { n: applicable.length }) : t('st.upd.agents.allOk')}</b><small title="{t('st.upd.agents.intro')} {info.agents_target}">{t('st.upd.agents.intro')} <span class="mono">{info.agents_target}</span>. {#if needServer}{t('st.upd.agents.needServer', { version: info.server.available ?? '' })}{/if}</small></span></div>
  {#if rolloutRunning}<p class="warnbox warn one">{t('st.upd.agents.rolloutRunning')}</p>{/if}

  <div class="a-ctl pfr">
    <span class="dim ordl">{t('st.upd.agents.order')}</span>
    <span class="seg" role="radiogroup" aria-label={t('st.upd.agents.orderAria')}>{#each modeOptions as o (o.v)}<button type="button" role="radio" aria-checked={mode === o.v} class:on={mode === o.v} disabled={!canAct} onclick={() => (mode = o.v as RolloutMode)}>{o.t}</button>{/each}</span>
    <label class="ck" title={t('st.upd.agents.stopOnError')}><input type="checkbox" bind:checked={stopOnError} /><span class="t-long">{t('st.upd.agents.stopOnError')}</span><span class="t-short">{t('st.upd.agents.stopOnErrorShort')}</span></label>
    <span class="grow"></span>
    <button class="btn sm" type="button" disabled={!canAct || selectedIds.length === 0} title={t('st.upd.agents.runSelected', { count: selectedIds.length })} onclick={() => run(selectedIds, selectedIds)}><span class="t-long">{t('st.upd.agents.runSelected', { count: selectedIds.length })}</span><span class="t-short">{t('st.upd.agents.runSelectedShort', { count: selectedIds.length })}</span></button>
    <button class="btn sm primary" type="button" disabled={!canAct || applicable.length === 0} title={t('st.upd.agents.runAll', { count: applicable.length })} onclick={() => run('all')}><span class="t-long">{t('st.upd.agents.runAll', { count: applicable.length })}</span><span class="t-short">{t('st.upd.agents.runAllShort', { count: applicable.length })}</span></button>
    {#if rolloutRunning}<button class="btn flat sm icon danger" type="button" disabled={stopping} title={t('st.upd.agents.stop')} aria-label={t('st.upd.agents.stop')} onclick={() => void stop()}><Icon name="square" size={14} /></button>{/if}
  </div>

  <div class="upd-scroll fill"><table class="tbl compact uag">
    <colgroup><col class="c-ck" /><col /><col class="c-ver" /><col class="c-st" /><col class="c-prog" /><col class="c-act" /></colgroup>
    <thead><tr>
      <th><input type="checkbox" aria-label={t('st.upd.agents.selectAll')} checked={allSelected} disabled={!canAct || applicable.length === 0} onchange={(e) => toggleAll(e.currentTarget.checked)} /></th>
      <th>{t('st.upd.agents.colServer')}</th><th>{t('st.upd.agents.colVersion')}</th><th>{t('st.upd.agents.colStatus')}</th><th class="hide-m">{t('st.upd.agents.colProgress')}</th><th></th>
    </tr></thead>
    <tbody>
      {#each info.agents as agent (agent.id)}
        {@const isApplicable = APPLICABLE.has(agent.status)}
        {@const st = stateOf(agent)}
        <tr>
          <td>{#if isApplicable}<input type="checkbox" aria-label={t('st.upd.agents.select', { name: agent.name })} bind:checked={picked[agent.id]} disabled={!canAct} />{/if}</td>
          <td class="srvc"><div class="cut"><b>{agent.name}</b></div><div class="dim cut" title="{agent.os} · {agent.address}">{shortOs(agent.os)} · {agent.address}</div><div class="nm-ver mono cut">{agent.version}</div></td>
          <td class="mono cut">{agent.version}</td>
          <td>{#if st}<span class="ust s-{st}" title={statusTitle(agent)}><span class="uic" aria-hidden="true">{#if st === 'run'}<span class="spin"><i></i><i></i></span>{:else if st === 'ok'}<Icon name="circle-check" size={16} />{:else if st === 'upd'}<Icon name="triangle-alert" size={16} />{:else}<Icon name="circle-x" size={16} />{/if}</span><span class="ut">{st === 'upd' && agent.target ? t('st.upd.ag.available', { version: agent.target }) : t(`st.upd.ag3.${st}`)}</span></span>{/if}</td>
          <td class="hide-m">{#if agent.status === 'updating' && agent.step}<span class="a-prog"><span class="bar lv-ok"><i style="width:{Math.round((agent.step / (agent.steps_total || 1)) * 100)}%"></i></span><small>{t('st.upd.agstep.of', { done: agent.step, total: agent.steps_total })}</small></span>{/if}</td>
          <td class="r">{#if isApplicable}<button class="btn flat sm icon" type="button" disabled={!canAct} onclick={() => run([agent.id])} title={t('st.upd.agents.update')} aria-label={t('st.upd.agents.update')}><Icon name="circle-arrow-up" size={14} /></button>{/if}</td>
        </tr>
      {:else}
        <tr><td colspan="6" class="dim">{t('st.upd.agents.empty')}</td></tr>
      {/each}
    </tbody>
  </table></div>
  </div>
</section>

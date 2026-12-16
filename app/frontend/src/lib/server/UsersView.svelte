<script lang="ts">
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import SearchField from '../SearchField.svelte';
  import { filterAccounts, type AccountRow, type AccountSession } from './users-view';

  // The accounts of a server, Linux and Windows alike: who is signed in now on top, then the table; a click on a row opens
  // the account in a dialog with its facts and actions, a right click opens the same actions as a menu.
  let { rows, sessions, hot, actions, onedit, onadd, onrefresh, canAdd, note = null }: {
    rows: AccountRow[];
    sessions: AccountSession[];
    /** The groups that give (almost) full access: they are marked. */
    hot: readonly string[];
    /** What can be done with an account. */
    actions: (name: string) => CtxItem[];
    /** Changes the rights or the groups; absent when the account cannot be changed. */
    onedit?: (name: string) => (() => void) | undefined;
    onadd: () => void;
    onrefresh: () => void;
    canAdd: boolean;
    note?: { text: string; bad: boolean } | null;
  } = $props();

  let q = $state('');
  let admins = $state(false);
  let online = $state(false);
  let system = $state(false);
  const shown = $derived(filterAccounts(rows, { admins, online, system, q }));
  const systemCount = $derived(rows.filter((r) => r.system).length);

  /** The account of the open dialog, by name: the record is read from the list, which is refreshed in the background. */
  let openName = $state('');
  const opened = $derived(rows.find((r) => r.name === openName) ?? null);
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);

  const sessionsOf = (name: string): AccountSession[] => sessions.filter((x) => x.user.toLowerCase() === name.toLowerCase());
  function openMenu(r: AccountRow, ev: MouseEvent): void {
    ev.preventDefault();
    menu = { x: ev.clientX, y: ev.clientY, items: actions(r.name) };
  }
  /** An action of the dialog may open a dialog or a question of its own: this one makes way. */
  function pick(run: () => void): void {
    openName = '';
    run();
  }
</script>

{#snippet marks(r: AccountRow)}
  {#if r.off}<span class="badge b-warn mini">{r.off}</span>{/if}{#if r.mark}<span class="badge b-mute mini">{r.mark}</span>{/if}
{/snippet}
{#snippet rightsBadge(r: AccountRow)}
  {#if r.rights}<span class="badge b-{r.rights.tone}">{r.rights.text}</span>{:else}<span class="dim">{t('acc.plain')}</span>{/if}
{/snippet}
{#snippet now(r: AccountRow)}
  {#if r.sessions > 0}<span class="state"><span class="dot"></span>{t('acc.sessionsN', { n: r.sessions })}</span>{:else}<span class="dim">—</span>{/if}
{/snippet}

<div class="sp-fill accounts">
  {#if sessions.length}
    <div class="who-now" aria-label={t('acc.now')}>
      {#each sessions as x (x.key)}
        <div class="sess"><span class="dot"></span><span class="two-l"><b>{x.user}</b><small>{x.sub}</small></span>
          {#if x.end}<button class="btn flat sm icon dng" type="button" onclick={x.end} title={t('acc.end')} aria-label={t('acc.end')}><Icon name="log-out" size={14} /></button>{/if}</div>
      {/each}
    </div>
  {/if}
  <div class="sp-tools">
    <SearchField placeholder={t('acc.search')} bind:value={q} />
    <button class="chip" type="button" aria-pressed={admins} onclick={() => (admins = !admins)}>{t('acc.f.admins')}</button>
    <button class="chip" type="button" aria-pressed={online} onclick={() => (online = !online)}>{t('acc.f.online')}</button>
    {#if systemCount}<button class="chip" type="button" aria-pressed={system} onclick={() => (system = !system)}>{t('acc.f.system')} <em>{systemCount}</em></button>{/if}
    <span class="grow"></span>
    <button class="btn flat sm icon" type="button" title={t('sp.refresh')} aria-label={t('sp.refresh')} onclick={onrefresh}><Icon name="refresh-cw" size={14} /></button>
    <button class="btn sm primary" type="button" disabled={!canAdd} onclick={onadd}><Icon name="user-plus" size={14} />{t('acc.add')}</button>
  </div>
  {#if note}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}
  <div class="panel flush fill"><table class="tbl rows tall">
    <thead><tr><th>{t('acc.col.user')}</th><th style="width:156px">{t('acc.col.rights')}</th><th class="col-groups" style="width:24%">{t('acc.col.groups')}</th><th class="col-last" style="width:150px">{t('acc.col.last')}</th><th style="width:110px">{t('acc.col.now')}</th></tr></thead>
    <tbody>
      {#each shown as r (r.name)}
        <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
        <tr data-row class:off={!!r.off} tabindex="0" onclick={() => (openName = r.name)} oncontextmenu={(e) => openMenu(r, e)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), (openName = r.name))}>
          <td><span class="who"><span class="who-av" class:mute={!!r.off || r.system}>{r.name.charAt(0).toUpperCase()}</span><span class="two-l"><span><b>{r.name}</b>{@render marks(r)}</span>{#if r.desc}<small>{r.desc}</small>{/if}</span></span></td>
          <td>{@render rightsBadge(r)}</td>
          <td class="col-groups" title={r.groups.join(', ')}>{#each r.groups.slice(0, 2) as g (g)}<span class="tag-s" class:hot={hot.includes(g)}>{g}</span> {:else}<span class="dim">—</span>{/each}{#if r.groups.length > 2}<span class="dim">+{r.groups.length - 2}</span>{/if}</td>
          <td class="col-last">{#if r.lastLogin}<span class="two-l"><span>{r.lastLogin}</span>{#if r.lastFrom}<small>{r.lastFrom}</small>{/if}</span>{:else}<span class="dim">{t('acc.never')}</span>{/if}</td>
          <td>{@render now(r)}</td>
        </tr>
      {:else}<tr><td colspan="5" class="dim">{t('acc.empty')}</td></tr>{/each}
    </tbody>
  </table></div>
</div>

{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

{#if opened}
  {@const r = opened}
  {@const edit = onedit?.(r.name)}
  {@const mine = sessionsOf(r.name)}
  <Modal title={r.name} onclose={() => (openName = '')}>
    {#if r.desc || r.off || r.mark}<div class="chips-s"><span class="dim">{r.desc}</span>{@render marks(r)}</div>{/if}
    <dl class="d-kv">
      <dt>{t('acc.col.rights')}</dt><dd>{@render rightsBadge(r)}</dd>
      <dt>{t('acc.col.groups')}</dt>
      <dd class="chips-s">{#each r.groups as g (g)}<span class="tag-s" class:hot={hot.includes(g)}>{g}</span>{:else}<span class="dim">—</span>{/each}
        {#if edit}<button class="btn sm ghost" type="button" onclick={() => pick(edit)}><Icon name="pencil" size={13} />{t('acc.change')}</button>{/if}</dd>
      <dt>{t('acc.col.last')}</dt><dd>{r.lastLogin ? [r.lastLogin, r.lastFrom].filter(Boolean).join(' · ') : t('acc.never')}</dd>
      <dt>{t('acc.col.now')}</dt><dd>{@render now(r)}</dd>
      {#each r.info as f (f.label)}<dt>{f.label}</dt><dd class:mono={f.mono}>{f.value}</dd>{/each}
    </dl>
    {#if mine.length}
      <div class="d-sec">
        <h5>{t('acc.sessions')}</h5>
        {#each mine as x (x.key)}
          <div class="d-line"><span class="two-l"><span>{x.sub}</span></span>{#if x.end}{@const end = x.end}<button class="btn flat sm icon dng" type="button" onclick={() => pick(end)} title={t('acc.end')} aria-label={t('acc.end')}><Icon name="log-out" size={14} /></button>{/if}</div>
        {/each}
      </div>
    {/if}
    {#snippet foot()}
      <div class="d-foot-btns">
        <!-- "props" changes the account: it stands beside the groups; ending sessions is offered while there are any -->
        {#each actions(r.name).filter((a) => a.key !== 'props' && !(a.key === 'kill' && a.disabled)) as a (a.key)}
          {#if a.danger}<span class="grow"></span>{/if}
          <button class="btn" class:danger={a.danger} type="button" disabled={a.disabled} onclick={() => pick(a.onselect!)}>{#if a.icon}<Icon name={a.icon} size={14} />{/if}{a.label}</button>
        {/each}
      </div>
    {/snippet}
  </Modal>
{/if}

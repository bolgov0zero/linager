<script lang="ts">
  import { splitId } from '../fleet';
  import { getActiveServer } from '../server-ctx';
  import { onMount } from 'svelte';
  import { chainOf, pathOf } from '../folders';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { portal } from '../portal';
  import { showToast } from '../toast';
  import KeyOpenForm from './KeyOpenForm.svelte';
  import { copySecret, secretClip, SECRET_CLIP_SECONDS } from './secret-clip';
  import { checkVaultKnown, closeVault, flush, keyState, loadDirectory, lockMinutes, touch, vault } from './store';
  import { accountOf, sectionsFor, type Entry, type KeyUse, type Known, type Sections, type Target } from './vault';

  // The key panel, under its button: the keys of the open vault that fit on the left, the card of the chosen one on the right (the
  // login and the password, to copy and paste by hand, and the buttons that fill the form or type the text). The same panel is in a
  // web resource, in the remote desktop (RDP) and in the Assistant. The button is always active: the panel is for copying as much as
  // for signing in. A locked vault shows the window of unlocking that the other lists of keys have.
  let { serverId, resourceId, use = 'web', canFill, hint = '', label = '', onact }: {
    serverId: string; /** The web resource, when it is one (a key can be bound to it). */ resourceId?: number; use?: KeyUse;
    /** Where the buttons that fill or type work (a page with a login form, a sign-in screen, the form of the RDP). */ canFill: boolean;
    /** What to say when they do not work (the key of the text); the text of the page without a form by default. */ hint?: string;
    /** The name of the button (a hint of it). */ label?: string;
    onact: (entry: Entry, action: 'login' | 'password' | 'signin') => void;
  } = $props();
  const name = $derived(label || t('web.key'));

  onMount(() => void checkVaultKnown());

  let button = $state<HTMLButtonElement | null>(null);
  let box = $state<HTMLDivElement | null>(null);
  let open = $state(false);
  let pos = $state({ right: 8, top: 0, max: 380 });
  let target = $state<Target>({ serverId: '', groupId: null });
  let known = $state<Known>({ servers: new Set(), groups: new Set() });
  let serverName = $state('');
  let groupName = $state('');
  let query = $state('');
  let chosen = $state('');
  let shown = $state<Record<string, boolean>>({});
  let showOthers = $state(false);

  function place(): void {
    if (!button) return;
    const r = button.getBoundingClientRect();
    pos = { right: Math.max(8, window.innerWidth - r.right), top: r.bottom + 6, max: Math.max(200, window.innerHeight - r.bottom - 16) };
  }
  async function show(): Promise<void> {
    place();
    open = true;
    query = '';
    shown = {};
    touch();
    try {
      // a device of the lists carries its Linager server: its keys are looked up there, by its plain id
      const at = splitId(serverId);
      const dir = await loadDirectory(false, at.server || getActiveServer());
      const here = dir.servers.find((s) => s.id === at.id);
      target = { serverId: at.id, resourceId, groupId: here?.group_id ?? null, groupChain: chainOf(dir.groups, here?.group_id ?? null) };
      serverName = here?.name ?? '';
      groupName = pathOf(dir.groups, target.groupId);
      known = { servers: new Set([...dir.servers.map((s) => s.id), ...dir.resources.map((r) => r.id)]), groups: new Set(dir.groups.map((g) => String(g.id))) };
    } catch {
      // the order is then by what is known
    }
  }
  const hide = (): void => void (open = false);

  const sections = $derived<Sections>($vault ? sectionsFor($vault.entries, target, known, use) : { here: [], group: [], all: [], other: [] });
  const q = $derived(query.trim().toLowerCase());
  const match = (e: Entry): boolean => !q || e.name.toLowerCase().includes(q) || accountOf(e).toLowerCase().includes(q);
  const groups = $derived([
    { key: 'here', title: serverName ? t('keys.pick.here', { name: serverName }) : t('keys.pick.thisServer'), list: sections.here.filter(match) },
    { key: 'group', title: t('keys.pick.group', { name: groupName }), list: sections.group.filter(match) },
    { key: 'all', title: t('keys.pick.all'), list: sections.all.filter(match) },
    ...(showOthers || q ? [{ key: 'other', title: t('keys.pick.other'), list: sections.other.filter(match) }] : []),
  ].filter((g) => g.list.length > 0));
  const flat = $derived(groups.flatMap((g) => g.list));
  const fitting = $derived(sections.here.length + sections.group.length + sections.all.length);
  const current = $derived(flat.find((e) => e.id === chosen) ?? flat[0] ?? null);

  async function copy(e: Entry, what: 'l' | 'p'): Promise<void> {
    touch();
    const ok = await copySecret(`${e.id}${what}`, what === 'l' ? accountOf(e) : e.password);
    showToast(ok ? t('keys.web.copied', { s: SECRET_CLIP_SECONDS }) : t('st.common.copyFailed'));
  }
  const left = (e: Entry, what: 'l' | 'p'): number | null => ($secretClip && $secretClip.id === `${e.id}${what}` ? $secretClip.left : null);
  function act(e: Entry, action: 'login' | 'password' | 'signin'): void {
    hide();
    touch();
    onact(e, action);
  }
  /** Closes the vault; what is not in the file yet is written first, and a vault that cannot be written is left open. */
  async function lock(): Promise<void> {
    if ($vault?.dirty) await flush();
    if ($vault?.dirty) return showToast(t('keys.web.closeDirty'));
    hide();
    closeVault();
  }

  function outside(ev: PointerEvent): void {
    if (open && !button?.contains(ev.target as Node) && !box?.contains(ev.target as Node)) hide();
  }
  const title = $derived(`${name} (${t('keys.state.' + $keyState)})`);
</script>

<svelte:window onpointerdown={outside} onresize={hide} onkeydown={(e) => open && e.key === 'Escape' && (e.stopPropagation(), hide())} />

<button bind:this={button} class="btn flat sm icon" type="button" data-keys={$keyState} aria-haspopup="dialog" aria-expanded={open}
  title={$keyState === 'none' ? name : title} aria-label={$keyState === 'none' ? name : title} onclick={() => (open ? hide() : void show())}><Icon name="key-round" size={14} /></button>

{#if open}
  {#if !$vault}
    <!-- the vault is locked: its unlocking is here, under the button, as in the other lists of keys -->
    <div bind:this={box} class="pop keylist kc-pop wkp-lock" use:portal={{ near: button }} role="dialog" aria-label={name} style="right:{pos.right}px;top:{pos.top}px;left:auto;width:320px">
      <div class="keyunlock"><KeyOpenForm compact onopened={() => { touch(); void show(); }} /></div>
    </div>
  {:else}
    <div bind:this={box} class="pop wkp" use:portal={{ near: button }} role="dialog" aria-label={name} style="right:{pos.right}px;top:{pos.top}px;left:auto;max-height:{pos.max}px">
      <div class="wkp-ls">
        <label class="wkp-find"><Icon name="search" size={14} /><input type="text" bind:value={query} placeholder={t('keys.web.find')} aria-label={t('keys.web.find')} autocomplete="off" spellcheck="false" /></label>
        <div class="wkp-scroll" role="listbox" aria-label={name}>
          {#each groups as g (g.key)}
            <div class="gh">{g.title}</div>
            {#each g.list as e (e.id)}
              <button class="it" class:on={current?.id === e.id} type="button" role="option" aria-selected={current?.id === e.id} onclick={() => (chosen = e.id)}><Icon name="key-round" size={14} /><span>{e.name}</span></button>
            {/each}
          {/each}
          {#if sections.other.length > 0 && !q}<button class="it more" type="button" onclick={() => (showOthers = !showOthers)}><span class="dim">{showOthers ? t('keys.pick.hideAll') : t('keys.pick.showAll', { n: sections.other.length })}</span></button>{/if}
        </div>
        <div class="wkp-ft"><Icon name="lock-open" size={12} /><span title={$lockMinutes > 0 ? t('keys.web.autolock', { n: $lockMinutes }) : t('keys.lock.off')}>{$lockMinutes > 0 ? t('keys.lock.m', { n: $lockMinutes }) : '∞'}</span><span class="grow"></span><button class="btn xs" type="button" title={t('keys.web.lock')} onclick={() => void lock()}>{t('keys.web.lockShort')}</button></div>
      </div>
      <div class="wkp-dt">
        {#if current}
          {@const e = current}
          <h4>{e.name}</h4>
          <p class="sub">{e.servers.some((s) => s.id === splitId(serverId).id || (resourceId !== undefined && s.id === `web:${resourceId}`)) ? (serverName ? t('keys.pick.here', { name: serverName }) : t('keys.pick.thisServer')) : (sections.group.includes(e) ? t('keys.pick.group', { name: groupName }) : sections.all.includes(e) ? t('keys.pick.all') : t('keys.pick.other'))}</p>
          <dl class="f"><dt>{t('keys.web.login')}</dt><dd class="mono" title={accountOf(e)}>{accountOf(e)}</dd>
            <span class="wkp-b"><button class="ib" class:ok={left(e, 'l') !== null} type="button" title={t('keys.web.copyLogin')} aria-label={t('keys.web.copyLogin')} onclick={() => void copy(e, 'l')}><Icon name={left(e, 'l') !== null ? 'check' : 'copy'} size={14} /></button></span></dl>
          <dl class="f"><dt>{t('keys.web.password')}</dt><dd class="mono pw">{shown[e.id] ? e.password : '••••••••••'}</dd>
            <span class="wkp-b"><button class="ib" type="button" title={shown[e.id] ? t('keys.web.hide') : t('keys.web.show')} aria-label={shown[e.id] ? t('keys.web.hide') : t('keys.web.show')} disabled={!e.password} onclick={() => { touch(); shown = { ...shown, [e.id]: !shown[e.id] }; }}><Icon name={shown[e.id] ? 'eye-off' : 'eye'} size={14} /></button>
              <button class="ib" class:ok={left(e, 'p') !== null} type="button" title={t('keys.web.copyPassword')} aria-label={t('keys.web.copyPassword')} disabled={!e.password} onclick={() => void copy(e, 'p')}><Icon name={left(e, 'p') !== null ? 'check' : 'copy'} size={14} />{#if left(e, 'p') !== null}<span class="cd">{left(e, 'p')}</span>{/if}</button></span></dl>
          {#if e.note}<dl class="f"><dt>{t('keys.web.note')}</dt><dd class="txt">{e.note}</dd><span></span></dl>{/if}
          {#if !canFill}<p class="hint note">{t(hint || 'keys.web.noForm')}</p>{/if}
          <div class="acts">
            <button class="btn flat icon" type="button" disabled={!canFill} title={`${t('keys.web.onlyLogin')}: ${t('keys.act.loginHint', { account: accountOf(e) })}`} aria-label={t('keys.web.onlyLogin')} onclick={() => act(e, 'login')}><Icon name="user" size={15} /></button>
            <button class="btn flat icon" type="button" disabled={!canFill || !e.password} title={`${t('keys.web.onlyPassword')}: ${t('keys.act.passwordHint')}`} aria-label={t('keys.web.onlyPassword')} onclick={() => act(e, 'password')}><Icon name="key-round" size={15} /></button>
            <button class="btn primary" type="button" disabled={!canFill || !e.password} title={t('keys.act.signinHint')} onclick={() => act(e, 'signin')}>{t('keys.act.signin')}</button>
          </div>
        {:else}
          <div class="none">{fitting === 0 ? t('keys.pick.none') : t('keys.web.nothingFound')}<br /><span class="hint">{fitting === 0 ? t('keys.web.noneHint') : ''}</span></div>
        {/if}
      </div>
    </div>
  {/if}
{/if}

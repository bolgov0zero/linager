<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ApiError, serverApi, type TagItem } from '../api';
  import { setSection } from '../route.svelte';
  import { loadWeb, web } from '../web/store.svelte';
  import { errorText } from '../errors';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { isAdmin } from '../me.svelte';
  import Modal from '../Modal.svelte';
  import { native, type TrayMode } from '../native';
  import TagChip from '../TagChip.svelte';
  import TagPicker from './TagPicker.svelte';
  import { showToast } from '../toast';

  // Settings of one server, in sections (a sidebar): the name it is shown under (an administrator), its tags (kept by the Linager server), the command that runs in a new terminal,
  // its connections in the tray menu (kept by the application) and the intermediary (web resources that only this server can reach).
  // offered lists what this server can open: the terminal always, remote desktop and Assistant by the agent.
  let { server, offered, nativeApp, onclose, onrenamed, onsaved, onautorun, onproxy }: {
    server: { id: string; name: string; hostname: string; tags: TagItem[]; autorun: string; autorunOn: boolean; proxy: { enabled: boolean; allow: string; supported: boolean } };
    offered: TrayMode[];
    nativeApp: boolean;
    onclose: () => void;
    onrenamed: (name: string) => void;
    onsaved: (tags: TagItem[]) => void;
    onautorun: (command: string, enabled: boolean) => void;
    onproxy: (enabled: boolean, allow: string) => void;
  } = $props();

  type Section = 'name' | 'tags' | 'autorun' | 'tray' | 'proxy';
  // svelte-ignore state_referenced_locally
  const SECTIONS: { id: Section; icon: string }[] = [
    ...(isAdmin() ? [{ id: 'name' as const, icon: 'pencil' }] : []),
    { id: 'tags', icon: 'tag' },
    { id: 'autorun', icon: 'terminal' },
    { id: 'tray', icon: 'panel-top' },
    { id: 'proxy', icon: 'route' },
  ];
  let section = $state<Section>(isAdmin() ? 'name' : 'tags');

  const MAX_TAGS = 20;
  const MAX_CHARS = 32;
  const MAX_AUTORUN = 2000;
  const canTags = isAdmin();
  const label: Record<TrayMode, string> = { terminal: 'tray.mode.terminal', rdp: 'tray.mode.rdp', asst: 'tray.mode.asst' };
  const icon: Record<TrayMode, string> = { terminal: 'terminal', rdp: 'monitor', asst: 'life-buoy' };

  const MAX_NAME = 64;
  // svelte-ignore state_referenced_locally
  let name = $state(server.name);
  // svelte-ignore state_referenced_locally
  let tags = $state<string[]>(server.tags.map((x) => x.name)); // a copy to edit: the dialog saves it as a whole
  // svelte-ignore state_referenced_locally
  const saved = server.tags.map((x) => x.name);
  // svelte-ignore state_referenced_locally
  let registry = $state<TagItem[]>([...server.tags]); // the tags that exist (for the colours and the suggestions)
  let draft = $state('');
  // svelte-ignore state_referenced_locally
  let autorun = $state(server.autorun); // the command that runs by itself in a new terminal
  // svelte-ignore state_referenced_locally
  let autorunOn = $state(server.autorunOn); // its switch: the command stays saved while the switch is off
  // svelte-ignore state_referenced_locally
  let proxyOn = $state(server.proxy.enabled);
  // svelte-ignore state_referenced_locally
  let limit = $state(server.proxy.allow.trim() !== ''); // the list of the allowed addresses is optional: without it every address is allowed
  // svelte-ignore state_referenced_locally
  let allow = $state(server.proxy.allow);
  let modes = $state<TrayMode[]>([]);
  let loaded = $state(false);
  let busy = $state(false);
  let error = $state('');

  const colorOf = (name: string): string | undefined => registry.find((x) => x.name.toLowerCase() === name.toLowerCase())?.color;
  const suggestions = $derived(registry.filter((x) => !tags.some((n) => n.toLowerCase() === x.name.toLowerCase())));

  /** The resources that go through this server (an administrator sees all of them). */
  const resources = $derived(web.list.filter((r) => r.server_id === server.id));

  onMount(async () => {
    if (canTags) {
      void loadWeb();
      try {
        registry = (await api.tags()).tags;
      } catch {
        // the suggestions are a convenience: typing a name still works
      }
    }
    if (nativeApp) {
      try {
        const r = await native.trayGet();
        modes = r.entries.find((e) => e.server_id === server.id)?.modes.filter((m) => offered.includes(m)) ?? [];
      } catch {
        // the tray is not available: the list stays empty
      }
    }
    loaded = true;
  });

  function addTag(name: string = draft): void {
    const v = name.split(/\s+/).filter(Boolean).join(' ');
    if (!v) return;
    if (v.length > MAX_CHARS) {
      error = t('ssm.tags.long', { n: MAX_CHARS });
      return;
    }
    if (tags.length >= MAX_TAGS) {
      error = t('ssm.tags.many', { n: MAX_TAGS });
      return;
    }
    error = '';
    if (!tags.some((x) => x.toLowerCase() === v.toLowerCase())) tags = [...tags, v];
    draft = '';
  }

  function toggle(m: TrayMode): void {
    modes = modes.includes(m) ? modes.filter((x) => x !== m) : [...modes, m];
  }

  async function save(): Promise<void> {
    if (draft.trim()) addTag();
    if (error) return;
    busy = true;
    error = '';
    try {
      let shown = server.name;
      // first: a name that is taken stops the save before anything else is written
      if (canTags && name.trim() !== server.name) {
        shown = (await api.serverRename(server.id, name.trim())).name;
        onrenamed(shown);
      }
      if (canTags && JSON.stringify(tags) !== JSON.stringify(saved)) {
        const r = await serverApi.setTags(server.id, tags);
        onsaved(r.tag_items);
      }
      if (canTags && (autorun.trimEnd() !== server.autorun || autorunOn !== server.autorunOn)) {
        const r = await serverApi.setTerminalAutorun(server.id, autorun, autorunOn && autorun.trim() !== '');
        onautorun(r.command, r.enabled);
      }
      if (canTags && (proxyOn !== server.proxy.enabled || (limit ? allow : '') !== server.proxy.allow)) {
        const r = await api.setProxy(server.id, proxyOn, limit ? allow : '');
        onproxy(r.enabled, r.allow);
      }
      if (nativeApp) await native.traySet(server.id, shown, modes);
      showToast(t('ssm.saved'));
      onclose();
    } catch (e) {
      error = e instanceof ApiError && e.status === 409 ? t('ssm.name.taken') : errorText(e);
    } finally {
      busy = false;
    }
  }
</script>

<Modal title={t('ssm.title', { name: server.name })} {onclose} wide>
  <form id="ssm-form" class="ssm" onsubmit={(e) => { e.preventDefault(); void save(); }}>
    <nav class="ssm-nav" aria-label={t('ssm.sections')}>
      {#each SECTIONS as sct (sct.id)}
        <button type="button" aria-current={section === sct.id ? 'true' : undefined} onclick={() => (section = sct.id)}>
          <Icon name={sct.icon} size={15} />{t(`ssm.sec.${sct.id}`)}
          {#if sct.id === 'tags' && tags.length > 0}<em>{tags.length}</em>{/if}
          {#if sct.id === 'autorun'}<span class="sdot" class:off={!autorunOn} title={autorunOn ? t('ssm.autorun.switch.on') : t('ssm.autorun.switch.off')}></span>{/if}
          {#if sct.id === 'proxy'}<span class="sdot" class:off={!proxyOn} title={proxyOn ? t('ssm.proxy.on') : t('ssm.proxy.off')}></span>{/if}
        </button>
      {/each}
    </nav>
    <div class="ssm-pane mdl-stack">
      {#if section === 'name'}
        <h4>{t('ssm.name')}</h4>
        <p class="dim">{t('ssm.name.hint')}</p>
        <span class="field"><input autocomplete="off" spellcheck="false" maxlength={MAX_NAME} placeholder={server.hostname} aria-label={t('ssm.name')} bind:value={name} /></span>
        <p class="dim">{t('ssm.name.host')} <b class="mono">{server.hostname}</b></p>
      {:else if section === 'tags'}
        <h4>{t('ssm.tags')}</h4>
        <p class="dim">{t('ssm.tags.hint')}</p>
        {#if tags.length}
          <div class="chips">
            {#each tags as tg (tg)}
              <TagChip name={tg} color={colorOf(tg)}>{#if canTags}<button class="btn xs" type="button" aria-label={t('ssm.tags.remove', { tag: tg })} onclick={() => (tags = tags.filter((x) => x !== tg))}><Icon name="x" size={12} /></button>{/if}</TagChip>
            {/each}
          </div>
        {:else}<p class="dim">{t('ssm.tags.none')}</p>{/if}
        {#if canTags}
          <TagPicker items={suggestions} taken={tags} bind:value={draft} placeholder={t('ssm.tags.add')} maxlength={MAX_CHARS} onpick={addTag} />
        {:else}<p class="dim">{t('ssm.tags.admin')}</p>{/if}
      {:else if section === 'autorun'}
        <h4>{t('ssm.autorun')}</h4>
        <p class="dim">{t('ssm.autorun.hint')}</p>
        {#if canTags}
          <div class="ssm-card">
            <label class="sw-row"><span><b>{t('ssm.autorun.switch')}</b><small>{autorunOn ? t('ssm.autorun.switch.on') : t('ssm.autorun.switch.off')}</small></span>
              <span class="sw"><input type="checkbox" bind:checked={autorunOn} /><i></i></span></label>
            {#if autorunOn}
              <textarea class="mono area" rows="5" maxlength={MAX_AUTORUN} spellcheck="false" autocomplete="off" placeholder={t('ssm.autorun.ph')} aria-label={t('ssm.autorun')} bind:value={autorun}></textarea>
            {:else if autorun.trim() !== ''}<p class="dim">{t('ssm.autorun.kept')}</p>{/if}
          </div>
        {:else}<p class="dim">{t('ssm.autorun.admin')}</p>{/if}
      {:else if section === 'tray'}
        <h4>{t('ssm.tray')}</h4>
        <p class="dim">{t('ssm.tray.hint')}</p>
        {#if !nativeApp}
          <p class="dim">{t('ssm.tray.browser')}</p>
        {:else}
          {#each offered as m (m)}
            <label class="ck"><input type="checkbox" disabled={!loaded} checked={modes.includes(m)} onchange={() => toggle(m)} /><Icon name={icon[m]} size={14} /><span>{t(label[m])}</span></label>
          {/each}
        {/if}
      {:else}
        <h4>{t('ssm.proxy')}</h4>
        <p class="dim">{t('ssm.proxy.hint')}</p>
        <div class="ssm-card">
          <label class="sw-row"><span><b>{t('ssm.proxy.switch')}</b><small>{proxyOn ? t('ssm.proxy.switch.on') : t('ssm.proxy.switch.off')}</small></span>
            <span class="sw"><input type="checkbox" bind:checked={proxyOn} disabled={!canTags || !server.proxy.supported} /><i></i></span></label>
          {#if proxyOn}
            <div class="ssm-info"><Icon name="waypoints" size={15} /><span>{t('ssm.proxy.count')} <b>{resources.length}</b></span>
              {#if canTags}<button class="lnk" type="button" onclick={() => { setSection('web'); onclose(); }}>{t('ssm.proxy.goto')}</button>{/if}</div>
            {#if resources.length}<div class="ssm-rs">{#each resources as r (r.id)}<span><Icon name={r.icon} size={13} />{r.name}</span>{/each}</div>{/if}
          {/if}
        </div>
        {#if !server.proxy.supported}<div class="ssm-warn"><Icon name="triangle-alert" size={15} /><span>{t('ssm.proxy.old')}</span></div>{/if}
        {#if !proxyOn && server.proxy.enabled && resources.length > 0}<div class="ssm-warn"><Icon name="triangle-alert" size={15} /><span>{t('ssm.proxy.offWarn', { n: resources.length })}</span></div>{/if}
        {#if proxyOn}
          <div class="ssm-card">
            <label class="sw-row"><span><b>{t('ssm.proxy.limit')}</b><small>{limit ? t('ssm.proxy.limit.on') : t('ssm.proxy.limit.off')}</small></span>
              <span class="sw"><input type="checkbox" bind:checked={limit} disabled={!canTags} /><i></i></span></label>
            {#if limit}
              <textarea class="mono area" rows="4" spellcheck="false" autocomplete="off" placeholder="127.0.0.1:3000" aria-label={t('ssm.proxy.limit')} disabled={!canTags} bind:value={allow}></textarea>
              <p class="dim">{t('ssm.proxy.limit.hint')}</p>
            {:else}<p class="dim">{t('ssm.proxy.limit.optional')}</p>{/if}
          </div>
        {/if}
        {#if !canTags}<p class="dim">{t('ssm.proxy.admin')}</p>{/if}
      {/if}
    </div>
  </form>
  {#snippet foot()}
    {#if error}<div class="err" role="alert">{error}</div>{/if}
    <span class="spacer"></span>
    <button class="btn" type="button" disabled={busy} onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" type="submit" form="ssm-form" disabled={busy}>{t('common.save')}</button>
  {/snippet}
</Modal>

<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { subtreesOf } from '../folders';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { showToast } from '../toast';
  import KeyBindList from './KeyBindList.svelte';
  import { bindables, fitBinding, type Directory } from './bind';
  import { USE_ICONS } from './labels';
  import { SECRET_CLIP_SECONDS, copySecret } from './secret-clip';
  import { loadDirectory, putEntry } from './store';
  import { LIMITS, USES, blankEntry, usesOf, withUses, type Entry, type KeyUse, type Ref } from './vault';

  // Adds a key (`entry` is null) or changes one, beside the list. The change goes into the open vault, which saves its file.
  let { entry, onsaved, oncancel, dirty = $bindable(false) }: { entry: Entry | null; onsaved: (id: string) => void; oncancel: () => void; dirty?: boolean } = $props();

  const start = untrack(() => entry ?? blankEntry());
  let name = $state(start.name);
  // where the key is used: any of the three, and all three is "Any"
  let uses = $state<KeyUse[]>(usesOf(start));
  const kind = $derived(withUses(uses));
  let groups = $state<Ref[]>(start.groups.map((g) => ({ ...g })));
  let servers = $state<Ref[]>(start.servers.map((s) => ({ ...s })));
  let login = $state(start.login);
  let domain = $state(start.domain);
  let password = $state(start.password);
  let note = $state(start.note);
  let shown = $state(false);
  let error = $state('');
  let dir = $state<Directory | null>(null);
  let dirFailed = $state(false);
  let binding = $state(false);

  onMount(() => {
    loadDirectory().then((d) => (dir = d), () => (dirFailed = true));
  });

  const snapshot = (): string => JSON.stringify([name, uses, groups, servers, login, domain, password, note]);
  const before = untrack(snapshot);
  $effect(() => {
    dirty = snapshot() !== before;
  });

  // what the panel does not know any more stays in the key until it is taken off here
  const goneGroups = $derived(dir ? groups.filter((g) => !dir!.groups.some((x) => String(x.id) === g.id)) : []);
  const goneServers = $derived(dir ? servers.filter((s) => !dir!.servers.some((x) => x.id === s.id) && !dir!.resources.some((x) => x.id === s.id)) : []);
  const boundGroups = $derived(groups.filter((g) => !goneGroups.some((x) => x.id === g.id)));
  const boundServers = $derived(servers.filter((s) => !goneServers.some((x) => x.id === s.id)));

  function applyBinding(pickedServers: string[], pickedGroups: number[]): void {
    if (!dir) return;
    const d = dir;
    const groupSet = subtreesOf(d.groups, pickedGroups); // a folder covers the folders under it
    const items = bindables(d, kind);
    const keepG = groups.filter((g) => !d.groups.some((x) => String(x.id) === g.id));
    const keepS = servers.filter((s) => !d.servers.some((x) => x.id === s.id) && !d.resources.some((x) => x.id === s.id)); // what the panel does not know any more
    groups = [...pickedGroups.map((id) => ({ id: String(id), name: d.groups.find((g) => g.id === id)?.name ?? String(id) })), ...keepG];
    // a server of a chosen group is covered by the group
    servers = [
      ...pickedServers.filter((id) => {
        const gid = items.find((s) => s.id === id)?.group_id;
        return gid == null || !groupSet.has(gid);
      }).map((id) => ({ id, name: items.find((s) => s.id === id)?.name ?? id })),
      ...keepS,
    ];
  }
  /** A use is switched on or off (at least one stays); what the key can no longer be bound to (a Linux server for the remote desktop, a server for a web login) is taken off the binding. */
  function toggleUse(u: KeyUse): void {
    const next = uses.includes(u) ? uses.filter((x) => x !== u) : USES.filter((x) => x === u || uses.includes(x));
    if (next.length === 0) return;
    uses = next;
    if (dir) servers = fitBinding(servers, dir, withUses(next));
  }
  const forget = (what: 'g' | 's', id: string): void => {
    if (what === 'g') groups = groups.filter((g) => g.id !== id);
    else servers = servers.filter((s) => s.id !== id);
  };

  const ALPHABET = 'abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789';
  function generate(): void {
    const bytes = new Uint8Array(20);
    crypto.getRandomValues(bytes);
    password = Array.from(bytes, (b) => ALPHABET[b % ALPHABET.length]).join('');
    shown = true;
  }
  async function copy(): Promise<void> {
    showToast((await copySecret(`${start.id}p`, password)) ? t('keys.web.copied', { s: SECRET_CLIP_SECONDS }) : t('term.copyFailed'));
  }
  function submit(): void {
    if (!name.trim() || !login.trim()) return void (error = t('keys.edit.need'));
    if (!putEntry({ id: start.id, name: name.trim(), ...kind, groups, servers, login: login.trim(), domain: domain.trim(), password, note: note.trim() })) return void (error = t('keys.err.limit'));
    dirty = false;
    onsaved(start.id);
  }
  const focus = (el: HTMLInputElement): void => el.focus();
</script>

<form class="kv-form" onsubmit={(e) => { e.preventDefault(); submit(); }}>
  <label class="fl wide"><span>{t('keys.f.name')}</span><span class="field"><input use:focus bind:value={name} maxlength={LIMITS.name} placeholder={t('keys.f.name.ph')} autocomplete="off" /></span></label>
  <div class="fl wide"><span>{t('keys.f.use')}</span>
    <div class="kv-pick">{#each USES as u (u)}<button class="k-{u}" type="button" aria-pressed={uses.includes(u)} onclick={() => toggleUse(u)}><Icon name={USE_ICONS[u]} size={14} />{t(`keys.type.${u}`)}</button>{/each}</div></div>
  <div class="fl wide"><span>{t('keys.f.bind')}</span>
    <div class="kv-bindbox">
      <button type="button" aria-expanded={binding} disabled={!dir} onclick={() => (binding = !binding)}>
        <span class="kv-chips">
          {#each boundGroups as g (g.id)}<span class="kv-chip">{t('keys.bind.group', { name: g.name })}</span>{/each}
          {#each boundServers as s (s.id)}<span class="kv-chip">{s.name}</span>{/each}
          {#if boundGroups.length + boundServers.length === 0}<span class="kv-chip all">{t('keys.bind.all')}</span>{/if}
        </span>
        <Icon name={binding ? 'chevron-down' : 'chevron-right'} size={14} />
      </button>
      {#if binding && dir}<KeyBindList {dir} {kind} servers={boundServers.map((s) => s.id)} groups={boundGroups.map((g) => Number(g.id))} onchange={applyBinding} />{/if}
    </div>
    {#if dirFailed}<span class="err-t">{t('keys.dirError')}</span>{/if}
    {#if goneGroups.length + goneServers.length}
      <div class="row"><small>{t('keys.gone.label')}</small>
        {#each goneGroups as g (g.id)}<button class="btn xs" style="width:auto;padding:0 8px" type="button" onclick={() => forget('g', g.id)}>{t('keys.gone.remove', { name: g.name })}</button>{/each}
        {#each goneServers as s (s.id)}<button class="btn xs" style="width:auto;padding:0 8px" type="button" onclick={() => forget('s', s.id)}>{t('keys.gone.remove', { name: s.name })}</button>{/each}</div>
    {/if}</div>
  <label class="fl"><span>{t('keys.f.login')}</span><span class="field"><input class="mono" bind:value={login} maxlength={LIMITS.login} autocomplete="off" spellcheck="false" autocapitalize="off" /></span></label>
  <label class="fl"><span>{t('keys.f.domain')}</span><span class="field"><input class="mono" bind:value={domain} maxlength={LIMITS.domain} autocomplete="off" spellcheck="false" autocapitalize="off" /></span></label>
  <div class="fl wide"><span>{t('keys.f.pass')}</span>
    <span class="field kv-pass"><input class="mono" type={shown ? 'text' : 'password'} bind:value={password} maxlength={LIMITS.password} autocomplete="new-password" spellcheck="false" aria-label={t('keys.f.pass')} />
      <button class="btn xs" type="button" title={shown ? t('keys.pass.hide') : t('keys.pass.show')} aria-label={shown ? t('keys.pass.hide') : t('keys.pass.show')} onclick={() => (shown = !shown)}><Icon name={shown ? 'eye-off' : 'eye'} size={14} /></button>
      <button class="btn xs" type="button" title={t('keys.pass.gen')} aria-label={t('keys.pass.gen')} onclick={generate}><Icon name="refresh-cw" size={14} /></button>
      <button class="btn xs" type="button" title={t('keys.copy.pass')} aria-label={t('keys.copy.pass')} disabled={!password} onclick={() => void copy()}><Icon name="copy" size={14} /></button></span></div>
  <label class="fl wide"><span>{t('keys.f.note')}</span><textarea class="ta" rows="2" bind:value={note} maxlength={LIMITS.note}></textarea></label>
  {#if error}<div class="err wide" role="alert">{error}</div>{/if}
  <div class="kv-foot wide">
    <button class="btn" type="button" onclick={oncancel}>{t('common.cancel')}</button>
    <button class="btn primary done-btn" type="submit" title={t('keys.edit.done')} aria-label={t('keys.edit.done')}><Icon name="check" size={16} /></button>
  </div>
</form>

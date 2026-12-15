<script lang="ts">
  import { ApiError, forServer, getActiveServer, serverApi2, type FileStat } from './api';
  import { confirmAsk } from './dialogs.svelte';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import { fmtBytes } from './status';
  import { showToast } from './toast';

  let { id, path, offline = false, onclose, ondone, linager = getActiveServer() }: { id: string; path: string; offline?: boolean; onclose: () => void; ondone: () => void; /** The Linager server of the machine. */ linager?: string } = $props();
  // svelte-ignore state_referenced_locally
  const sapi = forServer(linager, serverApi2);

  let st = $state<FileStat | null>(null);
  let error = $state('');
  let notice = $state('');
  let busy = $state(false);
  // permission bits: index 0..8 = owner r w x, group r w x, other r w x
  let bits = $state<boolean[]>(Array(9).fill(false));
  let special = $state({ suid: false, sgid: false, sticky: false });
  let octal = $state('');
  let owner = $state('');
  let group = $state('');
  let recursive = $state(false);
  let du = $state<{ size: number; files: number; dirs: number; truncated: boolean } | null>(null);

  const dir = $derived(st?.type === 'dir');
  // what differs from the file as it is now
  const validOctal = $derived(/^[0-7]{3,4}$/.test(octal));
  const permsChanged = $derived(!!st && validOctal && parseInt(octal, 8) !== (parseInt(st.mode, 8) || 0));
  const ownerChanged = $derived(!!st && (owner.trim() !== st.owner || group.trim() !== st.group));
  const dirty = $derived(permsChanged || ownerChanged);
  const locked = $derived(offline || !!st?.protected || st?.type === 'link' || busy);

  function fromMode(m: string): void {
    const n = parseInt(m, 8) || 0;
    bits = Array.from({ length: 9 }, (_, i) => !!(n & (1 << (8 - i))));
    special = { suid: !!(n & 0o4000), sgid: !!(n & 0o2000), sticky: !!(n & 0o1000) };
    octal = (n & 0o7777).toString(8).padStart(4, '0');
  }
  function toNumber(): number {
    let n = 0;
    bits.forEach((b, i) => {
      if (b) n |= 1 << (8 - i);
    });
    if (special.suid) n |= 0o4000;
    if (special.sgid) n |= 0o2000;
    if (special.sticky) n |= 0o1000;
    return n;
  }
  function sync(): void {
    octal = toNumber().toString(8).padStart(4, '0');
  }
  function fromOctal(): void {
    if (/^[0-7]{3,4}$/.test(octal)) fromMode(octal);
  }

  async function load(): Promise<void> {
    try {
      st = await sapi.fileStat(id, path);
      fromMode(st.mode);
      owner = st.owner;
      group = st.group;
    } catch {
      error = t('files.props.loadFailed');
    }
  }
  $effect(() => {
    void path;
    void load();
  });

  const when = (s: number): string => (s > 0 ? new Date(s * 1000).toLocaleString() : t('files.props.unknown'));
  const kind = (k: string): string => t(`files.kind.${k}`);

  async function calc(): Promise<void> {
    try {
      du = await sapi.fileDu(id, path);
    } catch {
      error = t('files.props.loadFailed');
    }
  }

  const canApply = $derived(!locked && validOctal && !!owner.trim() && !!group.trim() && (dirty || recursive));

  /** One button for both: what was changed is written. With "all the contents" and nothing changed, both go to the contents. */
  async function apply(): Promise<void> {
    if (!st || !canApply) return;
    const mode = octal;
    const who = owner.trim();
    const grp = group.trim();
    const setOwner = ownerChanged || (recursive && !dirty);
    const setPerms = permsChanged || (recursive && !dirty);
    const sp = setPerms && (special.suid || special.sgid || special.sticky);
    // a change of the owner, of special bits or of a whole folder is confirmed, and says what it will do
    if (setOwner || sp || recursive) {
      const lines = [
        ...(setOwner ? [t('files.props.confirmOwner', { owner: who, group: grp })] : []),
        ...(setPerms ? [t('files.props.confirmPerms', { mode })] : []),
        ...(recursive ? [t('files.props.confirmRec')] : []),
        t('files.props.confirmWarn'),
      ];
      if (!(await confirmAsk({ title: t('files.props.confirmTitle'), text: lines.join('\n'), ok: t('files.props.confirm'), danger: true }))) return;
    }
    busy = true;
    error = '';
    notice = '';
    let written = false;
    try {
      // the owner first: a change of the owner takes the setuid and setgid bits off, so the rights go after it
      if (setOwner) {
        await sapi.fileChown(id, path, who, grp, recursive);
        written = true;
      }
      if (setPerms) {
        await sapi.fileChmod(id, path, mode, recursive, recursive || sp);
        written = true;
      }
      notice = t('files.props.applied');
    } catch (e) {
      error = e instanceof ApiError && e.code ? e.code : t('sp.err.action');
    } finally {
      if (written) {
        ondone();
        await load();
        recursive = false;
      }
      busy = false;
    }
  }

  async function copyPath(): Promise<void> {
    try {
      await navigator.clipboard.writeText(st?.path ?? path);
      showToast(t('st.common.copied'));
    } catch {
      showToast(t('st.common.copyFailed'));
    }
  }
  const ROWS = ['owner', 'group', 'other'] as const;
  const COLS = ['read', 'write', 'exec'] as const;
  const SPECIAL = ['suid', 'sgid', 'sticky'] as const;
  function flip(i: number): void {
    bits[i] = !bits[i];
    sync();
  }
  function flipSpecial(k: (typeof SPECIAL)[number]): void {
    special[k] = !special[k];
    sync();
  }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onclose()} />

<div class="dlg-scrim" role="presentation" onclick={(e) => e.target === e.currentTarget && onclose()}>
  <div class="dlg props" role="dialog" aria-modal="true" aria-label={t('files.props.title')}>
    <header class="pr-head">
      <Icon name={dir ? 'folder' : 'file-text'} size={22} />
      <div class="pr-name">
        <h3>{st?.name ?? t('files.props.title')}</h3>
        {#if st}<small class="mono"><span>{st.path}</span><button class="btn xs" type="button" title={t('files.props.copyPath')} aria-label={t('files.props.copyPath')} onclick={() => void copyPath()}><Icon name="copy" size={12} /></button></small>{/if}
      </div>
      <button class="btn xs" type="button" aria-label={t('files.props.close')} onclick={onclose}><Icon name="x" size={15} /></button>
    </header>
    {#if error}<div class="err" role="alert">{error}</div>{/if}
    {#if st}
      <dl class="pr-facts">
        <div><dt>{t('files.props.size')}</dt><dd>{fmtBytes(st.size)}</dd></div>
        {#if dir}
          <div><dt>{t('files.props.content')}</dt><dd>{#if du}{du.truncated ? t('files.props.calcPartial', { size: fmtBytes(du.size), files: du.files, dirs: du.dirs }) : t('files.props.calcResult', { size: fmtBytes(du.size), files: du.files, dirs: du.dirs })}{:else}<button class="btn sm" type="button" onclick={calc}>{t('files.props.calc')}</button>{/if}</dd></div>
        {:else}
          <div><dt>{t('files.props.type')}</dt><dd>{kind(st.type)}{#if st.mime} · {st.mime}{/if}</dd></div>
        {/if}
        <div><dt>{t('files.props.created')}</dt><dd>{when(st.btime)}</dd></div>
        <div title="{t('files.props.accessed')}: {when(st.atime)}"><dt>{t('files.props.modified')}</dt><dd>{when(st.mtime)}</dd></div>
        {#if st.link_target}<div class="wide"><dt>{t('files.props.target')}</dt><dd class="mono">{st.link_target}</dd></div>{/if}
      </dl>
      {#if st.protected}<div class="banner">{t('files.props.system')}</div>{:else if st.type === 'link'}<p class="dim">{t('files.props.linkNote')}</p>{:else if offline}<p class="dim">{t('files.props.offline')}</p>{/if}
      <div class="pr-cap">
        <span class="pr-h">{t('files.props.perms')}</span>
        <span class="field"><input class="mono" aria-label={t('files.props.octal')} title={t('files.props.octal')} bind:value={octal} maxlength="4" disabled={locked} oninput={fromOctal} /></span>
      </div>
      <div class="pr-who">
        {#each ROWS as r, ri (r)}
          <span class="dim">{t(`files.props.${r}`)}</span>
          {#if r === 'owner'}<span class="field"><input bind:value={owner} aria-label={t('files.props.owner')} disabled={locked} spellcheck="false" /></span>
          {:else if r === 'group'}<span class="field"><input bind:value={group} aria-label={t('files.props.group')} disabled={locked} spellcheck="false" /></span>
          {:else}<span class="dim pr-rest">{t('files.props.rest')}</span>{/if}
          <span class="pr-rwx">
            {#each COLS as c, ci (c)}<button class="mono" type="button" aria-pressed={bits[ri * 3 + ci]} aria-label="{t(`files.props.${r}`)}: {t(`files.props.${c}`)}" title={t(`files.props.${c}`)} disabled={locked} onclick={() => flip(ri * 3 + ci)}>{c[0] === 'e' ? 'x' : c[0]}</button>{/each}
          </span>
        {/each}
      </div>
      <div class="pr-special">
        {#each SPECIAL as k (k)}<button type="button" aria-pressed={special[k]} disabled={locked} onclick={() => flipSpecial(k)}>{t(`files.props.${k}`)}</button>{/each}
      </div>
      {#if notice}<div class="ok-t" role="status">{notice}</div>{/if}
    {:else if !error}<p class="dim">{t('dash.loading')}</p>{/if}
    <footer class="pr-foot">
      {#if dir}<label class="ck"><input type="checkbox" bind:checked={recursive} disabled={locked} />{t('files.props.recursive')}</label>{/if}
      <span class="grow"></span>
      <button class="btn" type="button" onclick={onclose}>{dirty ? t('files.props.cancel') : t('files.props.close')}</button>
      <button class="btn primary" type="button" disabled={!canApply} onclick={() => void apply()}>{t('files.props.apply')}</button>
    </footer>
  </div>
</div>

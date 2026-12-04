<script lang="ts">
  import { onMount } from 'svelte';
  import { ApiError, qsApi, subscribeLive, type QSAddress, type QSFile, type QSTagRow } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import { isUnauthorized } from '../errors';
  import { i18n, t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { native } from '../native';
  import { TAG_COLORS } from '../tag-colors';
  import TagChip from '../TagChip.svelte';
  import { showToast } from '../toast';
  import QSFileModal from './QSFileModal.svelte';
  import QSLogModal from './QSLogModal.svelte';

  // Quick Support (administrators): the programs that were issued, with the download and the revocation, and the tags of
  // Quick Support, which say which operators see which computers. The tags of the servers are another list.
  let { onauthlost }: { onauthlost: () => void } = $props();

  const MAX_CHARS = 32;
  const APP_NAME = 'Linager_QS.exe';
  let files = $state<QSFile[]>([]);
  let addresses = $state<QSAddress[]>([]);
  let tags = $state<QSTagRow[]>([]);
  let loaded = $state(false);
  let error = $state('');
  let busy = $state(false);
  let editing = $state<{ file: QSFile | null } | null>(null);
  let editError = $state('');
  let logOf = $state<QSFile | null>(null);
  let newName = $state('');
  let newColor = $state<string>('gray');
  let names = $state<Record<number, string>>({});
  let picking = $state<number | null>(null);

  function fail(e: unknown): string {
    if (isUnauthorized(e)) {
      onauthlost();
      return '';
    }
    if (e instanceof ApiError && e.status === 409) return t('qs.tags.exists');
    if (e instanceof ApiError && e.status === 503) return t('qs.files.noProgram');
    if (e instanceof ApiError && e.status === 422 && e.code) return e.code;
    return t('common.genericError');
  }
  async function load(): Promise<void> {
    try {
      const [f, tg] = await Promise.all([qsApi.files(), qsApi.tags()]);
      files = f.files;
      addresses = f.addresses;
      tags = tg.tags;
      names = {};
    } catch (e) {
      error = fail(e);
    } finally {
      loaded = true;
    }
  }
  /** Runs a change, then reads the lists again. */
  async function run(action: () => Promise<unknown>): Promise<boolean> {
    if (busy) return false;
    busy = true;
    error = '';
    try {
      await action();
      await load();
      return true;
    } catch (e) {
      error = fail(e);
      return false;
    } finally {
      busy = false;
    }
  }

  async function saveFile(label: string, picked: number[], address: string): Promise<void> {
    const cur = editing;
    if (!cur || busy) return;
    busy = true;
    editError = '';
    try {
      if (cur.file) await qsApi.fileUpdate(cur.file.id, label, picked);
      else await qsApi.fileCreate(label, picked, address);
      editing = null;
      await load();
    } catch (e) {
      editError = fail(e);
    } finally {
      busy = false;
    }
  }
  async function download(f: QSFile): Promise<void> {
    if (busy) return;
    busy = true;
    error = '';
    try {
      const r = await native.download(qsApi.fileDownloadPath(f.id), APP_NAME);
      if (r.saved) showToast(t('qs.files.saved', { path: r.saved }));
    } catch (e) {
      error = e instanceof Error && 'status' in e && (e as { status: number }).status === 503 ? t('qs.files.noProgram') : t('qs.files.downloadFailed');
    } finally {
      busy = false;
    }
  }
  async function revoke(f: QSFile): Promise<void> {
    const ok = await confirmAsk({ title: t('qs.files.revoke'), text: t('qs.files.revokeText', { name: f.label, n: f.connected }), ok: t('qs.files.revoke'), danger: true });
    if (ok) await run(() => qsApi.fileRevoke(f.id));
  }

  async function removeFile(f: QSFile): Promise<void> {
    const ok = await confirmAsk({ title: t('qs.files.delete'), text: t('qs.files.deleteText', { name: f.label }), ok: t('qs.files.delete'), danger: true });
    if (ok) await run(() => qsApi.fileDelete(f.id));
  }

  const clean = (v: string): string => v.split(/\s+/).filter(Boolean).join(' ');
  async function addTag(): Promise<void> {
    const name = clean(newName);
    if (name && (await run(() => qsApi.tagCreate(name, newColor)))) newName = '';
  }
  async function rename(tag: QSTagRow): Promise<void> {
    const name = clean(names[tag.id] ?? tag.name);
    if (name && name !== tag.name) await run(() => qsApi.tagUpdate(tag.id, name, tag.color));
  }
  async function recolor(tag: QSTagRow, color: string): Promise<void> {
    picking = null;
    if (color !== tag.color) await run(() => qsApi.tagUpdate(tag.id, tag.name, color));
  }
  async function removeTag(tag: QSTagRow): Promise<void> {
    const ok = await confirmAsk({ title: t('qs.tags.delete'), text: t('qs.tags.deleteText', { name: tag.name, files: tag.files, users: tag.users }), ok: t('qs.tags.delete'), danger: true });
    if (ok) await run(() => qsApi.tagDelete(tag.id));
  }
  const day = (iso: string): string => new Date(iso).toLocaleDateString(i18n.locale);

  onMount(() => {
    void load();
    // the number of the connected computers follows the server
    return subscribeLive(() => void qsApi.files().then((r) => (files = r.files)).catch(() => undefined), ['quicksupport']);
  });
</script>

<div class="set-sec">
  <h3>{t('qs.files.title')}</h3>
  <p class="dim">{t('qs.files.hint')}</p>
  <p class="warnbox warn" role="note">{t('qs.files.antivirus')}</p>
  <div class="row"><span class="grow"></span><button class="btn primary" type="button" disabled={!loaded} onclick={() => { editError = ''; editing = { file: null }; }}><Icon name="plus" size={14} />{t('qs.files.new')}</button></div>
  {#if error}<div class="err" role="alert">{error}</div>{/if}
  {#if !loaded}<p class="dim">{t('dash.loading')}</p>
  {:else if files.length === 0}<p class="dim">{t('qs.files.empty')}</p>
  {:else}
    <ul class="set-list">
      {#each files as f (f.id)}
        <li class="qs-li" class:off={!!f.revoked_at}>
          <div class="row">
            <span class="two-l grow">
              <b>{f.label}</b>
              <small class="dim">{t('qs.files.meta', { date: day(f.created_at), login: f.created_by })} · <span class="mono">{f.server}</span></small>
            </span>
            {#each f.tags as tag (tag.id)}<TagChip name={tag.name} color={tag.color} />{/each}
            {#if f.revoked_at}<span class="badge b-mute">{t('qs.files.revoked', { date: day(f.revoked_at) })}</span>
            {:else if f.connected > 0}<span class="badge b-ok">{t('qs.files.connected', { n: f.connected })}</span>{/if}
            <button class="btn sm icon" type="button" title={t('qs.log.open')} aria-label={t('qs.log.open')} onclick={() => (logOf = f)}><Icon name="scroll-text" size={13} /></button>
            {#if f.revoked_at}
              <button class="btn sm danger" type="button" disabled={busy} onclick={() => void removeFile(f)}><Icon name="trash-2" size={13} />{t('qs.files.delete')}</button>
            {:else}
              <button class="btn sm" type="button" disabled={busy} onclick={() => void download(f)}><Icon name="download" size={13} />{t('qs.files.download')}</button>
              <button class="btn sm icon" type="button" title={t('qs.files.edit')} aria-label={t('qs.files.edit')} disabled={busy} onclick={() => { editError = ''; editing = { file: f }; }}><Icon name="pencil" size={13} /></button>
              <button class="btn sm danger" type="button" disabled={busy} onclick={() => void revoke(f)}>{t('qs.files.revoke')}</button>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<div class="set-sec">
  <h3>{t('qs.tags.title')}</h3>
  <p class="dim">{t('qs.tags.hint')}</p>
  <form class="mdl-stack" onsubmit={(e) => { e.preventDefault(); void addTag(); }}>
    <div class="row">
      <span class="field grow"><input maxlength={MAX_CHARS} autocomplete="off" spellcheck="false" placeholder={t('st.tags.new')} aria-label={t('st.tags.new')} bind:value={newName} /></span>
      <button class="btn primary" type="submit" disabled={busy || !clean(newName)}>{t('st.tags.add')}</button>
    </div>
    <div class="tpick" role="group" aria-label={t('st.tags.color')}>
      {#each TAG_COLORS as c (c)}
        <button class="tsw tc-{c}" type="button" title={t(`st.tags.c.${c}`)} aria-label={t(`st.tags.c.${c}`)} aria-pressed={newColor === c} onclick={() => (newColor = c)}></button>
      {/each}
    </div>
  </form>
  {#if loaded && tags.length === 0}<p class="dim">{t('qs.tags.empty')}</p>
  {:else}
    <ul class="set-list">
      {#each tags as tag (tag.id)}
        <li class="tag-li">
          <div class="row">
            <button class="tsw tc-{tag.color}" type="button" title={t('st.tags.color')} aria-label={t('st.tags.color')} aria-expanded={picking === tag.id} disabled={busy} onclick={() => (picking = picking === tag.id ? null : tag.id)}></button>
            <span class="field grow"><input maxlength={MAX_CHARS} autocomplete="off" spellcheck="false" aria-label={t('st.tags.rename')} value={names[tag.id] ?? tag.name} oninput={(e) => (names[tag.id] = e.currentTarget.value)} onkeydown={(e) => e.key === 'Enter' && void rename(tag)} /></span>
            <span class="dim nowrap">{t('qs.tags.counts', { files: tag.files, users: tag.users })}</span>
            <button class="btn sm" type="button" disabled={busy || !clean(names[tag.id] ?? tag.name) || clean(names[tag.id] ?? tag.name) === tag.name} onclick={() => void rename(tag)}>{t('st.tags.save')}</button>
            <button class="btn sm danger" type="button" disabled={busy} onclick={() => void removeTag(tag)}>{t('st.tags.delete')}</button>
          </div>
          {#if picking === tag.id}
            <div class="tpick" role="group" aria-label={t('st.tags.color')}>
              {#each TAG_COLORS as c (c)}
                <button class="tsw tc-{c}" type="button" title={t(`st.tags.c.${c}`)} aria-label={t(`st.tags.c.${c}`)} aria-pressed={tag.color === c} onclick={() => void recolor(tag, c)}></button>
              {/each}
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>

{#if editing}
  <QSFileModal file={editing.file} {tags} {addresses} {busy} error={editError} onsave={(l, tg, a) => void saveFile(l, tg, a)} onclose={() => (editing = null)} />
{/if}

{#if logOf}<QSLogModal file={logOf} onclose={() => (logOf = null)} {onauthlost} />{/if}

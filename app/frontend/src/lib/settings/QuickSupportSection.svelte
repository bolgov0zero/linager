<script lang="ts">
  import SetHead from './SetHead.svelte';
  import { onMount } from 'svelte';
  import { ApiError, qsApi, subscribeLive, type QSAddress, type QSFile, type QSPlatform, type QSTagRow } from '../api';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { confirmAsk } from '../dialogs.svelte';
  import { isUnauthorized } from '../errors';
  import { i18n, t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { native } from '../native';
  import TagChip from '../TagChip.svelte';
  import { showToast } from '../toast';
  import QSFileModal from './QSFileModal.svelte';
  import QSLogModal from './QSLogModal.svelte';
  import TagList, { type ListTag } from './TagList.svelte';

  // Quick Support (administrators): the programs that were issued, with the download and the revocation, and the tags of
  // Quick Support, which say which operators see which computers. The tags of the servers are another list.
  let { onauthlost }: { onauthlost: () => void } = $props();

  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let files = $state<QSFile[]>([]);
  let addresses = $state<QSAddress[]>([]);
  let tags = $state<QSTagRow[]>([]);
  let loaded = $state(false);
  let error = $state('');
  let busy = $state(false);
  let editing = $state<{ file: QSFile | null } | null>(null);
  let editError = $state('');
  let logOf = $state<QSFile | null>(null);
  let tagError = $state('');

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
  const PROGRAMS: Record<QSPlatform, string> = { windows: 'Linager_QS.exe', 'android-view': 'Linager_QS_screen.apk', android: 'Linager_QS.apk' };
  /** The same file as a program for Windows or as one of the two applications for Android. */
  function pick(f: QSFile, ev: MouseEvent): void {
    const r = (ev.currentTarget as HTMLElement).getBoundingClientRect();
    menu = { x: r.left, y: r.bottom + 2, items: [
      { key: 'windows', icon: 'monitor', label: 'Windows', hint: 'exe', onselect: () => void download(f, 'windows') },
      { key: 'android-view', icon: 'smartphone', label: t('qs.files.androidView'), hint: 'apk', onselect: () => void download(f, 'android-view') },
      { key: 'android', icon: 'smartphone', label: t('qs.files.androidControl'), hint: 'apk', onselect: () => void download(f, 'android') },
    ] };
  }
  async function download(f: QSFile, platform: QSPlatform): Promise<void> {
    if (busy) return;
    busy = true;
    error = '';
    try {
      const r = await native.download(qsApi.fileDownloadPath(f.id, platform), PROGRAMS[platform]);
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

  /** A change of the tags: what goes wrong is said at the tags, not at the files above them. */
  async function runTag(action: () => Promise<unknown>): Promise<boolean> {
    error = '';
    tagError = '';
    const ok = await run(action);
    if (!ok) {
      tagError = error;
      error = '';
    }
    return ok;
  }
  const rows = $derived<ListTag[]>(tags.map((x) => ({ id: x.id, name: x.name, color: x.color, a: x.files, b: x.users })));
  const addTag = (name: string, color: string): Promise<boolean> => runTag(() => qsApi.tagCreate(name, color));
  const saveTag = (tag: ListTag, name: string, color: string): Promise<boolean> => runTag(() => qsApi.tagUpdate(tag.id, name, color));
  const removeTag = (tag: ListTag): Promise<boolean> => runTag(() => qsApi.tagDelete(tag.id));
  const day = (iso: string): string => new Date(iso).toLocaleDateString(i18n.locale);

  onMount(() => {
    void load();
    // the number of the connected computers follows the server
    return subscribeLive(() => void qsApi.files().then((r) => (files = r.files)).catch(() => undefined), ['quicksupport']);
  });
</script>

<div class="set-sec">
  <SetHead title={t('st.settings.section.quicksupport')} lead={t('st.settings.lead.quicksupport')}>
    <button class="btn primary" type="button" disabled={!loaded} onclick={() => { editError = ''; editing = { file: null }; }}><Icon name="plus" size={14} />{t('qs.files.new')}</button>
  </SetHead>
  <p class="warnbox warn" role="note">{t('qs.files.antivirus')}</p>
  <p class="dim">{t('qs.files.android')}</p>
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
            <button class="btn flat sm icon" type="button" title={t('qs.log.open')} aria-label={t('qs.log.open')} onclick={() => (logOf = f)}><Icon name="scroll-text" size={13} /></button>
            {#if f.revoked_at}
              <button class="btn flat sm icon dng" type="button" title={t('qs.files.delete')} aria-label={t('qs.files.delete')} disabled={busy} onclick={() => void removeFile(f)}><Icon name="trash-2" size={13} /></button>
            {:else}
              <button class="btn flat sm icon" type="button" title={t('qs.files.download')} aria-label={t('qs.files.download')} aria-haspopup="menu" disabled={busy} onclick={(e) => pick(f, e)}><Icon name="download" size={13} /></button>
              <button class="btn flat sm icon" type="button" title={t('qs.files.edit')} aria-label={t('qs.files.edit')} disabled={busy} onclick={() => { editError = ''; editing = { file: f }; }}><Icon name="pencil" size={13} /></button>
              <button class="btn flat sm icon dng" type="button" title={t('qs.files.revoke')} aria-label={t('qs.files.revoke')} disabled={busy} onclick={() => void revoke(f)}><Icon name="x" size={14} /></button>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<TagList title={t('qs.tags.title')} hint={t('qs.tags.hint')} empty={t('qs.tags.empty')} tags={rows} {loaded} {busy} error={tagError}
  columns={[{ label: t('qs.tags.col.files'), icon: 'file' }, { label: t('qs.tags.col.operators'), icon: 'users' }]}
  deleteText={(x) => t('qs.tags.deleteText', { name: x.name, files: x.a, users: x.b })} onadd={addTag} onsave={saveTag} onremove={removeTag} />

{#if editing}
  <QSFileModal file={editing.file} {tags} {addresses} {busy} error={editError} onsave={(l, tg, a) => void saveFile(l, tg, a)} onclose={() => (editing = null)} />
{/if}

{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}
{#if logOf}<QSLogModal file={logOf} onclose={() => (logOf = null)} {onauthlost} />{/if}

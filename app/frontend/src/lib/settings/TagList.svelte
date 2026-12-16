<script lang="ts" module>
  /** A tag as the list shows it: the two numbers are what the columns count. */
  export type ListTag = { id: number; name: string; color: string; a: number; b: number };
  export type TagColumn = { label: string; icon: string };
</script>

<script lang="ts">
  import Icon from '../Icon.svelte';
  import SetHead from './SetHead.svelte';
  import { t } from '../i18n.svelte';
  import { TAG_COLORS } from '../tag-colors';
  import TagChip from '../TagChip.svelte';

  // A registry of tags (those of the servers and those of Quick Support): a table, a new tag in its first line, and the change
  // and the removal made in the line itself, with no dialog.
  let { title, hint, empty, tags, columns, max, loaded, busy, error = '', page = false, deleteText, onadd, onsave, onremove }: {
    title: string;
    hint: string;
    empty: string;
    tags: ListTag[];
    columns: [TagColumn, TagColumn];
    /** The most tags there can be, when there is a limit. */
    max?: number;
    loaded: boolean;
    busy: boolean;
    error?: string;
    /** The registry is a page of its own (a head with the title) and not a group of another page. */
    page?: boolean;
    deleteText: (tag: ListTag) => string;
    onadd: (name: string, color: string) => Promise<boolean>;
    onsave: (tag: ListTag, name: string, color: string) => Promise<boolean>;
    onremove: (tag: ListTag) => Promise<boolean>;
  } = $props();

  const MAX_CHARS = 32;
  let newName = $state('');
  let newColor = $state<string>('gray');
  let palette = $state(false);
  let search = $state('');
  let editing = $state<number | null>(null);
  let name = $state('');
  let color = $state<string>('gray');
  let asking = $state<number | null>(null);

  const clean = (v: string): string => v.split(/\s+/).filter(Boolean).join(' ');
  const full = $derived(max !== undefined && tags.length >= max);
  const shown = $derived(tags.filter((x) => x.name.toLocaleLowerCase().includes(clean(search).toLocaleLowerCase())));

  function close(): void {
    editing = null;
    asking = null;
  }
  function edit(tag: ListTag): void {
    close();
    palette = false;
    editing = tag.id;
    name = tag.name;
    color = tag.color;
  }
  async function add(): Promise<void> {
    const n = clean(newName);
    if (!n || busy || full || !(await onadd(n, newColor))) return;
    newName = '';
    newColor = 'gray';
    palette = false;
  }
  async function save(tag: ListTag): Promise<void> {
    const n = clean(name);
    if (!n || busy) return;
    if ((n === tag.name && color === tag.color) || (await onsave(tag, n, color))) close();
  }
  async function remove(tag: ListTag): Promise<void> {
    if (!busy && (await onremove(tag))) close();
  }
  function keys(e: KeyboardEvent, tag: ListTag): void {
    if (e.key === 'Enter') void save(tag);
    else if (e.key === 'Escape') {
      e.stopPropagation();
      close();
    }
  }
  const focus = (el: HTMLInputElement): void => el.focus();
</script>

{#snippet swatches(selected: string, pick: (c: string) => void)}
  <div class="tpick" role="group" aria-label={t('st.tags.color')}>
    {#each TAG_COLORS as c (c)}
      <button class="tsw tc-{c}" type="button" title={t(`st.tags.c.${c}`)} aria-label={t(`st.tags.c.${c}`)} aria-pressed={selected === c} onclick={() => pick(c)}></button>
    {/each}
  </div>
{/snippet}

<div class="set-sec" class:sub={!page}>
  {#snippet find()}<span class="field tgl-find"><Icon name="search" size={14} /><input autocomplete="off" spellcheck="false" placeholder={t('st.tags.find')} aria-label={t('st.tags.find')} bind:value={search} /></span>{/snippet}
  {#if page}
    <SetHead {title} lead={hint}>{@render find()}</SetHead>
  {:else}
    <div class="set-gh"><h4 class="gr-t">{title}</h4>{#if loaded}<span class="tgl-n" title={max === undefined ? undefined : t('st.tags.count', { n: tags.length, max })}>{tags.length}</span>{/if}<span class="grow"></span>{@render find()}</div>
    <p class="dim">{hint}</p>
  {/if}
  {#if error}<div class="err" role="alert">{error}</div>{/if}
  <section class="set-grp">
    <div class="set-gh"><h4 class="gr-t">{t('st.tags.new')}</h4></div>
    <div class="pf-list">
      <form class="tgl-new tgl-new2" onsubmit={(e) => { e.preventDefault(); void add(); }}>
        <div class="tgl-nf">
          <span class="field"><input maxlength={MAX_CHARS} autocomplete="off" spellcheck="false" placeholder={t('st.tags.newPh')} aria-label={t('st.tags.new')} bind:value={newName} /></span>
          <div class="tgl-pal">{@render swatches(newColor, (c) => (newColor = c))}</div>
        </div>
        <button class="btn primary" type="submit" disabled={busy || !clean(newName) || full}><Icon name="plus" size={14} />{t('st.tags.add')}</button>
      </form>
    </div>
  </section>

  <section class="set-grp">
  {#if page}<div class="set-gh"><h4 class="gr-t">{title} · {tags.length}</h4></div>{/if}
  <div class="panel flush tgl">
    {#if !loaded}<p class="tgl-empty">{t('dash.loading')}</p>
    {:else if tags.length === 0}<p class="tgl-empty">{empty}</p>
    {:else}
      <div class="tgl-row tgl-head"><span>{t('st.tags.col.tag')}</span><span>{columns[0].label}</span><span>{columns[1].label}</span><span></span></div>
      {#each shown as tag (tag.id)}
        {#if editing === tag.id}
          <div class="tgl-edit tc-{color}">
            <div class="row">
              <span class="field grow"><input use:focus maxlength={MAX_CHARS} autocomplete="off" spellcheck="false" aria-label={t('st.tags.rename')} bind:value={name} onkeydown={(e) => keys(e, tag)} /></span>
              <button class="btn sm icon primary" type="button" disabled={busy || !clean(name)} title={t('st.tags.done')} aria-label={t('st.tags.done')} onclick={() => void save(tag)}><Icon name="check" size={14} /></button>
              <button class="btn flat sm icon" type="button" title={t('common.cancel')} aria-label={t('common.cancel')} onclick={close}><Icon name="x" size={14} /></button>
            </div>
            {@render swatches(color, (c) => (color = c))}
          </div>
        {:else if asking === tag.id}
          <div class="tgl-ask" role="alertdialog" aria-label={t('st.tags.delete')}>
            <span>{deleteText(tag)}</span>
            <button class="btn sm danger" type="button" disabled={busy} onclick={() => void remove(tag)}>{t('st.tags.delete')}</button>
            <button class="btn sm" type="button" onclick={close}>{t('common.cancel')}</button>
          </div>
        {:else}
          <div class="tgl-row">
            <span class="tgl-name"><TagChip name={tag.name} color={tag.color} /></span>
            <span><span class="tgl-cnt" class:zero={!tag.a} title="{columns[0].label}: {tag.a}"><Icon name={columns[0].icon} size={12} />{tag.a}</span></span>
            <span><span class="tgl-cnt" class:zero={!tag.b} title="{columns[1].label}: {tag.b}"><Icon name={columns[1].icon} size={12} />{tag.b}</span></span>
            <span class="tgl-acts">
              <button class="btn flat sm icon" type="button" title={t('st.tags.edit')} aria-label="{t('st.tags.edit')}: {tag.name}" disabled={busy} onclick={() => edit(tag)}><Icon name="pencil" size={13} /></button>
              <button class="btn flat sm icon dng tgl-del" type="button" title={t('st.tags.delete')} aria-label="{t('st.tags.delete')}: {tag.name}" disabled={busy} onclick={() => { close(); palette = false; asking = tag.id; }}><Icon name="trash-2" size={13} /></button>
            </span>
          </div>
        {/if}
      {:else}<p class="tgl-empty">{t('st.tags.nothing')}</p>{/each}
    {/if}
  </div>
  </section>
</div>

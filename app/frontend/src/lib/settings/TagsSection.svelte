<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ApiError, type TagRow } from '../api';
  import { isUnauthorized } from '../errors';
  import { t } from '../i18n.svelte';
  import TagList, { type ListTag } from './TagList.svelte';

  // The tag registry: the tags that were typed in the settings of servers and the ones made here. A tag can be renamed and
  // recoloured (servers and grants keep it), and deleted (it goes off every server and out of every grant).
  let { onauthlost }: { onauthlost: () => void } = $props();

  const MAX_CHARS = 32;
  let tags = $state<TagRow[]>([]);
  let max = $state(200);
  let loaded = $state(false);
  let error = $state('');
  let busy = $state(false);

  function fail(e: unknown): void {
    if (isUnauthorized(e)) return onauthlost();
    if (e instanceof ApiError && e.status === 409) error = t('st.tags.exists');
    else if (e instanceof ApiError && e.status === 400) error = t('st.tags.invalid', { n: MAX_CHARS });
    else if (e instanceof ApiError && e.status === 422) error = t('st.tags.full', { n: max });
    else error = t('st.tags.failed');
  }
  async function load(): Promise<void> {
    try {
      const r = await api.tags();
      tags = r.tags;
      max = r.max;
    } catch (e) {
      fail(e);
    } finally {
      loaded = true;
    }
  }
  /** Runs a change, then reloads the list (the order and the counts come from the server). */
  async function run(action: () => Promise<unknown>): Promise<boolean> {
    if (busy) return false;
    busy = true;
    error = '';
    try {
      await action();
      await load();
      return true;
    } catch (e) {
      fail(e);
      return false;
    } finally {
      busy = false;
    }
  }
  const rows = $derived<ListTag[]>(tags.map((x) => ({ id: x.id, name: x.name, color: x.color, a: x.servers, b: x.users })));
  const add = (name: string, color: string): Promise<boolean> => run(() => api.tagCreate(name, color));
  // only what was changed is sent
  const save = (tag: ListTag, name: string, color: string): Promise<boolean> => run(() => api.tagUpdate(tag.id, { ...(name !== tag.name ? { name } : {}), ...(color !== tag.color ? { color } : {}) }));
  const remove = (tag: ListTag): Promise<boolean> => run(() => api.tagDelete(tag.id));
  onMount(() => void load());
</script>

<TagList page title={t('st.settings.section.tags')} hint={t('st.settings.lead.tags')} empty={t('st.tags.empty')} tags={rows} {max} {loaded} {busy} {error}
  columns={[{ label: t('st.tags.col.servers'), icon: 'computer' }, { label: t('st.tags.col.users'), icon: 'users' }]}
  deleteText={(x) => t('st.tags.deleteText', { name: x.name, servers: x.a, users: x.b })} onadd={add} onsave={save} onremove={remove} />

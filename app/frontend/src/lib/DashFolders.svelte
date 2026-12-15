<script lang="ts">
  import type { Group, ServerCard } from './api';
  import SideGrip from './SideGrip.svelte';
  import { side } from './side-width.svelte';
  import { buildTree, foldersWith, looseOf, serverNode, subtreeIds, type FolderNode } from './folders';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import { isAdmin, isAdminOn } from './me.svelte';
  import { getServerPref, setServerPref } from './prefs';
  import { getActiveServer } from './server-ctx';
  import type { ServerState } from './servers.svelte';

  // The sidebar of the dashboard: the tree of the folders with the number of servers in each (everything under a folder counts).
  // The choice is 'all', 'none' (the servers outside any folder) or the id of a folder. With several Linager servers open each one is the
  // top of its own tree: its node, then its folders; the node is chosen as "s:<profile>", the devices outside a folder of it as "n:<profile>".
  // A server that is not signed in shows its state in place of the tree.
  let { groups, cards, value, onselect, heads = [], onstate }: {
    groups: (Group & { sid?: string })[];
    cards: (ServerCard & { sid?: string })[];
    value: string;
    onselect: (v: string) => void;
    /** The Linager servers when there are several: the node of each, with its state. */
    heads?: { sid: string; title: string; state: ServerState }[];
    /** The action of a server that is not signed in (sign in, retry, check). */
    onstate?: (sid: string, state: ServerState) => void;
  } = $props();

  const FKEY = 'linager.dashboard.folded';
  let folded = $state<Record<string, boolean>>(((): Record<string, boolean> => {
    try {
      const ids: unknown = JSON.parse(getServerPref(getActiveServer(), FKEY) || '[]');
      return Array.isArray(ids) ? Object.fromEntries(ids.filter((x): x is number | string => typeof x === 'number' || typeof x === 'string').map((x) => [String(x), true])) : {};
    } catch {
      return {};
    }
  })());
  function fold(key: string | number): void {
    folded[String(key)] = !folded[String(key)];
    setServerPref(getActiveServer(), FKEY, JSON.stringify(Object.keys(folded).filter((k) => folded[k]).map((k) => (/^\d+$/.test(k) ? Number(k) : k))));
  }

  const many = $derived(heads.length > 1);
  const known = $derived(new Set(groups.map((g) => g.id)));
  const inServer = (sid: string | undefined) => <T extends { sid?: string }>(x: T): boolean => !many || x.sid === sid;

  /** The folder rows of the servers (one server: all of them). */
  function rowsOf(sid: string | undefined): { node: FolderNode; n: number }[] {
    const gs = groups.filter(inServer(sid));
    const cs = cards.filter(inServer(sid));
    const out: { node: FolderNode; n: number }[] = [];
    const walk = (nodes: FolderNode[]): void => {
      for (const node of nodes) {
        const ids = subtreeIds(gs, node.id);
        out.push({ node, n: cs.filter((c) => c.group_id !== null && ids.has(c.group_id)).length });
        if (!folded[String(node.id)]) walk(node.children);
      }
    };
    // the administrator manages the folders and sees the empty ones too
    walk(buildTree((sid ? isAdminOn(sid) : isAdmin()) ? gs : foldersWith(gs, cs)));
    return out;
  }
  const looseOfServer = (sid: string | undefined): number => cards.filter(inServer(sid)).filter((c) => c.group_id === null || !known.has(c.group_id)).length;
  const dotOf: Record<ServerState, string> = { ok: '', login: 'warn', wait: 'warn', down: 'off', pin: 'crit' };
</script>

{#snippet tree(sid: string | undefined, base: number)}
  {#each rowsOf(sid) as e (e.node.id)}
    <div class="con-fo" class:on={value === String(e.node.id)} style="--d:{e.node.depth + base}">
      {#if e.node.children.length > 0}<button class="cv" type="button" aria-label={t('dash.side.fold')} aria-expanded={!folded[String(e.node.id)]} onclick={() => fold(e.node.id)}><Icon name={folded[String(e.node.id)] ? 'chevron-right' : 'chevron-down'} size={13} /></button>{:else}<span class="cv"></span>{/if}
      <button class="nm" type="button" onclick={() => onselect(String(e.node.id))}><span>{e.node.name}</span><em>{e.n}</em></button>
    </div>
  {/each}
  <!-- the devices outside a folder are a row of their own only where there are folders to tell them from -->
  {#if looseOfServer(sid) > 0 && groups.some(inServer(sid))}
    <button class="con-srv" class:on={value === (many ? looseOf(sid ?? '') : 'none')} style="--d:{base}" type="button" onclick={() => onselect(many ? looseOf(sid ?? '') : 'none')}><Icon name="folder" size={14} /><span class="nm">{t('dash.group.none')}</span><em>{looseOfServer(sid)}</em></button>
  {/if}
{/snippet}

<aside class="con-side dash-side" style:width="{side.w}px" aria-label={t('dash.side.title')}>
  <div class="con-head"><Icon name="folders" size={14} />{t('dash.side.title')}</div>
  <div class="con-list">
    <button class="con-srv" class:on={value === 'all'} type="button" onclick={() => onselect('all')}><Icon name="computer" size={14} /><span class="nm">{t('dash.side.all')}</span><em>{cards.length}</em></button>
    {#if many}
      {#each heads as h (h.sid)}
        <div class="sv-blk">
          {#if h.state === 'ok'}
            <div class="sv-node" class:on={value === serverNode(h.sid)}>
              <button class="cv" type="button" aria-label={t('dash.side.fold')} aria-expanded={!folded[`srv:${h.sid}`]} onclick={() => fold(`srv:${h.sid}`)}><Icon name={folded[`srv:${h.sid}`] ? 'chevron-right' : 'chevron-down'} size={13} /></button>
              <button class="nm" type="button" onclick={() => onselect(serverNode(h.sid))}><Icon name="server" size={14} /><span>{h.title}</span><i class="dot {dotOf[h.state]}"></i><em>{cards.filter((c) => c.sid === h.sid).length}</em></button>
            </div>
            {#if !folded[`srv:${h.sid}`]}{@render tree(h.sid, 1)}{/if}
          {:else}
            <div class="sv-node bad t-{h.state === 'down' || h.state === 'pin' ? 'crit' : 'warn'}">
              <span class="cv"></span>
              <button class="nm" type="button" title={t(`srv.state.${h.state}`)}><Icon name="server" size={14} /><span>{h.title}</span><span class="stic" title={t(`srv.state.${h.state}`)}><Icon name={h.state === 'login' ? 'lock' : h.state === 'down' ? 'wifi-off' : h.state === 'wait' ? 'clock' : 'triangle-alert'} size={14} /></span></button>
              {#if h.state !== 'wait'}<button class="btn icon ghost sv-ab" type="button" title={t(h.state === 'login' ? 'srv.signin' : h.state === 'down' ? 'srv.retry' : 'srv.check')} aria-label={t(h.state === 'login' ? 'srv.signin' : h.state === 'down' ? 'srv.retry' : 'srv.check')} onclick={() => onstate?.(h.sid, h.state)}><Icon name={h.state === 'login' ? 'log-in' : h.state === 'down' ? 'refresh-cw' : 'shield-check'} size={15} /></button>{/if}
            </div>
          {/if}
        </div>
      {/each}
    {:else}
      {@render tree(undefined, 0)}
    {/if}
  </div>
  <SideGrip />
</aside>

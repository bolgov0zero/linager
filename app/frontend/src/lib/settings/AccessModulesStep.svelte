<script lang="ts">
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { ALL_GROUPS, CONSOLE_GROUPS, CONSOLE_MODULES, droppedModules, effectiveModules, needsConnection, ROOT_MODULES, type Draft, type ModuleGroup } from './access-model';

  // What an operator can do on the devices. Without the Devices section only what the Console reaches is offered; at least one
  // way to connect is required.
  let { draft = $bindable(), tosections }: { draft: Draft; tosections: () => void } = $props();

  const groups = $derived(draft.devices ? ALL_GROUPS : CONSOLE_GROUPS);
  // two columns: with every group the first three stand on the left, without the section one on each side
  const columns = $derived<ModuleGroup[][]>([groups.slice(0, draft.devices ? 3 : 1), groups.slice(draft.devices ? 3 : 1)]);
  const missing = $derived(needsConnection(draft));
  const root = $derived(effectiveModules(draft).some((m) => ROOT_MODULES.includes(m)));
  const dropped = $derived(droppedModules(draft));
  const pageOnly = ALL_GROUPS.flatMap((g) => g.modules).filter((m) => !CONSOLE_MODULES.includes(m));
  const label = (m: string): string => (m === 'virt' ? t('sp.virt') : m === 'assistant_view' ? t('st.acc.modname.assistant_view') : t(`st.users.mod.${m}`));
  const flip = (m: string): void => void (draft = { ...draft, modules: draft.modules.includes(m) ? draft.modules.filter((x) => x !== m) : [...draft.modules, m] });
  function flipGroup(g: ModuleGroup): void {
    const all = g.modules.every((m) => draft.modules.includes(m));
    const rest = draft.modules.filter((m) => !g.modules.includes(m));
    draft = { ...draft, modules: all ? rest : [...rest, ...g.modules] };
  }
</script>

{#if missing}<p class="warnbox warn" role="alert">{t('st.ax.mod.needConnect')}</p>{/if}
<div class="ax-mods">
  {#each columns as column, i (i)}
    <div class="ax-col">
      {#each column as g (g.key)}
        <div class="ax-group" class:need={g.key === 'connect' && missing}>
          <div class="ax-h"><span>{t(`st.ax.mod.group.${g.key}`)}</span>{#if g.key === 'connect'}<em>{t('st.ax.mod.required')}</em>{/if}<span class="grow"></span><button class="btn xs" type="button" title={t('st.ax.mod.group')} aria-label={t('st.ax.mod.group')} onclick={() => flipGroup(g)}><Icon name="list-checks" size={13} /></button></div>
          <div class="ax-box">
            {#each g.modules as m (m)}
              <label class="ax-mod">
                <input type="checkbox" checked={draft.modules.includes(m)} onchange={() => flip(m)} />
                <span><b>{label(m)}</b><small>{t(`st.acc.mod.${m}`)}</small></span>
                {#if ROOT_MODULES.includes(m)}<span class="badge b-warn">{t('st.acc.modules.root')}</span>{/if}
              </label>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/each}
</div>
{#if !draft.devices}
  <div class="ax-info"><Icon name="info" size={15} /><span>{t('st.ax.mod.hidden', { list: pageOnly.map(label).join(', ') })}{#if dropped.length > 0} {t('st.ax.mod.dropped', { list: dropped.map(label).join(', ') })}{/if}</span><button class="btn sm" type="button" onclick={tosections}>{t('st.ax.mod.toSections')}</button></div>
{/if}
{#if root}<p class="warnbox warn" role="status">{t('st.acc.modules.rootWarn')}</p>{/if}

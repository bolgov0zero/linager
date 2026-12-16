<script lang="ts">
  import { ApiError, assistantApi, type AssistSettings } from '../api';
  import { i18n, t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import Switch from '../Switch.svelte';
  import { callAt } from '../fleet';
  import { showToast } from '../toast';
  import { COLORS, FPS_STEPS, MBIT_STEPS, PRESET_ICONS, PRESET_IDS, PRESETS, presetOf } from './quality';
  import { assistSettings, refreshAllAssistSettings, setAssistSettings } from './settings';
  import { canDecodeVp9 } from './video';

  // The menu of the picture of the Assistant, opened from its bar: the way the screen is carried, one of three qualities, the
  // pointer and, folded, the fine settings. A choice is saved and taken at once; it is one for all computers and clients.
  let { serverId, anchor, computerVp9, computerEffects = null, watch = false, onclose }: {
    serverId: string;
    /** The button the menu hangs under. */
    anchor: DOMRect;
    /** The computer can send VP9 (null: not connected, not known). */
    computerVp9: boolean | null;
    /** The wallpaper and the effects of the computer can be switched off; null: not a Windows computer, or not known. */
    computerEffects?: boolean | null;
    watch?: boolean;
    onclose: () => void;
  } = $props();

  let el = $state<HTMLDivElement | null>(null);
  let pos = $state({ left: 0, top: 0 });
  let more = $state(false);
  let error = $state('');

  const settings = $derived($assistSettings[serverId] ?? null);
  const preset = $derived(settings ? presetOf(settings) : 'custom');
  // a server of an earlier version says nothing of codecs
  const serverVp9 = $derived(settings?.codec !== undefined);
  const note = $derived(
    !settings || settings.codec !== 'vp9' ? ''
      : !canDecodeVp9() ? t('assist.q.noVp9App')
        : computerVp9 === false ? t('assist.q.noVp9Computer') : '',
  );
  const num = (n: number): string => n.toLocaleString(i18n.locale === 'ru' ? 'ru-RU' : 'en-GB');

  async function load(): Promise<void> {
    try {
      setAssistSettings(serverId, await callAt(serverId, (dev) => assistantApi.settings(dev)));
      error = '';
    } catch (e) {
      error = e instanceof ApiError && e.code ? e.code : t('common.genericError');
    }
  }
  $effect(() => {
    void serverId;
    void load();
  });

  // one save at a time, and the last choice wins
  let saving = false;
  let next: AssistSettings | null = null;
  async function change(patch: Partial<AssistSettings>): Promise<void> {
    if (!settings) return;
    next = { ...settings, ...patch };
    setAssistSettings(serverId, next);
    if (saving) return;
    saving = true;
    try {
      while (next) {
        const draft: AssistSettings = next;
        next = null;
        await callAt(serverId, (dev) => assistantApi.saveSettings(dev, draft));
      }
      error = '';
      refreshAllAssistSettings();
    } catch (e) {
      next = null;
      showToast(e instanceof ApiError && e.code ? e.code : t('common.genericError'));
      await load();
    } finally {
      saving = false;
    }
  }

  // under its button, inside the window
  $effect(() => {
    if (!el) return;
    void more;
    void settings;
    pos = {
      left: Math.max(6, Math.min(anchor.right - el.offsetWidth, innerWidth - el.offsetWidth - 6)),
      top: Math.max(6, Math.min(anchor.bottom + 6, innerHeight - el.offsetHeight - 6)),
    };
  });

  const outside = (e: Event): void => {
    if (el && !el.contains(e.target as Node)) onclose();
  };
</script>

<svelte:window onpointerdowncapture={outside} onkeydown={(e) => e.key === 'Escape' && onclose()} onresize={onclose} />

<div class="aq pop" bind:this={el} style:left="{pos.left}px" style:top="{pos.top}px" role="dialog" aria-label={t('assist.quality')}>
  {#if !settings}
    <p class="aq-foot">{error || t('dash.loading')}</p>
  {:else}
    {#if serverVp9}
      <div class="seg aq-seg" role="group" aria-label={t('assist.q.method')}>
        {#each ['tiles', 'vp9'] as const as c (c)}<button type="button" aria-pressed={(settings.codec ?? 'tiles') === c} onclick={() => change({ codec: c })}>{t(`assist.codec.${c}`)}</button>{/each}
      </div>
      {#if note}<p class="aq-note" role="status">{note}</p>{/if}
    {/if}
    {#each PRESET_IDS as id (id)}
      <button type="button" class="aq-item" aria-pressed={preset === id} onclick={() => change(PRESETS[id])}>
        <Icon name={PRESET_ICONS[id]} size={16} />
        <span class="aq-g">{t(`assist.q.${id}`)}<small>{t('assist.q.figure', { mbit: num(PRESETS[id].mbit), fps: PRESETS[id].fps })}</small></span>
        <span class="aq-tick"><Icon name="check" size={16} /></span>
      </button>
    {/each}
    <div class="aq-line"></div>
    {#if !watch}
      <div class="aq-item"><Icon name="mouse-pointer-2" size={16} /><span class="aq-g">{t('assist.q.cursor')}</span><Switch checked={settings.show_cursor === true} label={t('assist.q.cursor')} onflip={() => change({ show_cursor: !settings.show_cursor })} /></div>
      {#if computerEffects !== null && settings.effects !== undefined}
        <div class="aq-item"><Icon name="monitor-cog" size={16} /><span class="aq-g">{t('assist.q.effects')}{#if !computerEffects}<small>{t('assist.q.effectsOld')}</small>{/if}</span><Switch checked={settings.effects === 'off'} disabled={!computerEffects} label={t('assist.q.effects')} onflip={() => change({ effects: settings.effects === 'off' ? 'on' : 'off' })} /></div>
      {/if}
    {/if}
    <button type="button" class="aq-item" aria-expanded={more} onclick={() => (more = !more)}>
      <Icon name="sliders-horizontal" size={16} /><span class="aq-g">{t('assist.q.more')}</span>
      <span class="aq-end">{preset === 'custom' ? t('assist.q.own') : ''}<Icon name={more ? 'chevron-up' : 'chevron-down'} size={14} /></span>
    </button>
    {#if more}
      <div class="aq-group">
        <div class="aq-name"><Icon name="video" size={15} />{t('assist.q.fps')}<em>{t('assist.q.fpsUnit')}</em></div>
        <div class="seg aq-seg">{#each FPS_STEPS as n (n)}<button type="button" aria-pressed={settings.fps === n} onclick={() => change({ fps: n })}>{n}</button>{/each}</div>
      </div>
      <div class="aq-group">
        <div class="aq-name"><Icon name="activity" size={15} />{t('assist.q.limit')}<em>{settings.nolimit ? t('assist.noLimit') : t('assist.mbit')}</em></div>
        <div class="seg aq-seg">
          {#each MBIT_STEPS as n (n)}<button type="button" aria-pressed={!settings.nolimit && settings.mbit === n} onclick={() => change({ mbit: n, nolimit: false })}>{num(n)}</button>{/each}
          <button type="button" aria-pressed={settings.nolimit} aria-label={t('assist.noLimit')} onclick={() => change({ nolimit: true })}>∞</button>
        </div>
      </div>
      {#if settings.codec !== 'vp9'}
        <div class="aq-group">
          <div class="aq-name"><Icon name="droplets" size={15} />{t('assist.q.colors')}</div>
          <div class="seg aq-seg">{#each COLORS as c (c)}<button type="button" aria-pressed={settings.colors === c} onclick={() => change({ colors: c })}>{t(`assist.q.color.${c}`)}</button>{/each}</div>
        </div>
      {/if}
      <div class="aq-item"><Icon name="refresh-cw" size={16} /><span class="aq-g">{t('assist.q.auto')}</span><Switch checked={settings.auto} label={t('assist.q.auto')} onflip={() => change({ auto: !settings.auto })} /></div>
      <button type="button" class="aq-item" onclick={() => change({ ...PRESETS.normal, auto: true, show_cursor: false, ...(settings.effects === undefined ? {} : { effects: 'on' as const }) })}><Icon name="rotate-ccw" size={16} /><span class="aq-g">{t('assist.q.reset')}</span></button>
    {/if}
    <div class="aq-line"></div>
    <p class="aq-foot"><Icon name="monitor" size={13} />{t('assist.q.scope')}</p>
  {/if}
</div>

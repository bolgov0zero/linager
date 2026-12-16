<script lang="ts">
  import { onMount } from 'svelte';
  import { api as rawApi, ApiError, forServer, getActiveServer, type Group, type JoinCommand, type JoinLink, type JoinLinkCreated } from '../api';
  import CustomSelect from '../CustomSelect.svelte';
  import Icon from '../Icon.svelte';
  import Hint from './Hint.svelte';
  import { folderOptions } from '../folders';
  import { confirmAsk } from '../dialogs.svelte';
  import { isUnauthorized } from '../errors';
  import { t } from '../i18n.svelte';
  import { fmtDateTime } from '../settings/upd-format';
  import { showToast } from '../toast';
  import { fmtClock } from './clock';
  import { fmtIn } from './link';

  let { active, groups, onauthlost, linager = getActiveServer() }: { active: boolean; groups: Group[]; onauthlost: () => void; /** The Linager server the link is for. */ linager?: string } = $props();
  // svelte-ignore state_referenced_locally
  const api = forServer(linager, rawApi);

  const POLL_MS = 5000;
  const TTLS = [900, 3600, 86400, 604800];
  const USES = [1, 3, 10, 0];

  let ttl = $state(3600);
  let uses = $state(1);
  let groupId = $state(0);
  let nets = $state('');
  let auto = $state(false);
  let busy = $state(false);
  let formError = $state('');

  /** The link just made: the token and the commands live only here, in memory, and are never stored anywhere. */
  let created = $state<JoinLinkCreated | null>(null);
  let createdWith = $state({ ttl: 3600, uses: 1, auto: false, group: 0, nets: [] as string[] });

  let links = $state<JoinLink[]>([]);
  let revoking = $state<Record<number, boolean>>({});
  let now = $state(Date.now());
  let platform = $state<'linux' | 'windows' | 'macos'>('linux');

  const ttlOptions = $derived(TTLS.map((v) => ({ v: String(v), t: t(`asv.link.ttl.${v}`) })));
  const usesOptions = $derived(USES.map((v) => ({ v: String(v), t: v === 0 ? t('asv.link.uses.0') : String(v) })));
  const groupOptions = $derived(folderOptions(groups, t('asv.group.none')));
  /** The command of a way for the chosen system; the server leaves out a way it has no address for. */
  const command = (kind: JoinCommand['kind']): JoinCommand | undefined => created?.commands.find((c) => c.kind === kind && (c.platform ?? 'linux') === platform);
  const WAYS = [
    { kind: 'external', icon: 'globe', title: 'asv.link.ext', who: 'asv.link.extHint' },
    { kind: 'local', icon: 'network', title: 'asv.link.loc', who: 'asv.link.locHint' },
  ] as const;
  /** The way whose button stands out: the external one, else the one there is. */
  const first = $derived(command('external') ? 'external' : 'local');

  /** What the card on the right says: of the link just made, else of the one the form would make. */
  const shown = $derived(created ? createdWith : { ttl, uses, auto, group: groupId, nets: parseNets(nets) ?? [] });
  const folderName = $derived(groupOptions.find((o) => o.v === String(shown.group))?.b ?? groupOptions.find((o) => o.v === String(shown.group))?.t ?? '');
  const used = $derived(links.find((l) => l.id === created?.id)?.uses ?? created?.uses ?? 0);
  const left = $derived(created ? created.expires_at - Math.floor(now / 1000) : 0);

  function parseNets(text: string): string[] | null {
    const list = text.split(',').map((s) => s.trim()).filter(Boolean);
    return list.every((n) => /^[0-9a-f:.]+(\/\d{1,3})?$/i.test(n)) ? list : null;
  }
  async function loadLinks(): Promise<void> {
    try {
      links = await api.joinLinks();
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
    }
  }
  async function create(): Promise<void> {
    if (busy) return;
    formError = '';
    const list = parseNets(nets);
    if (list === null) {
      formError = t('asv.link.netsBad');
      return;
    }
    busy = true;
    try {
      created = await api.joinLinkCreate({ ttl_seconds: ttl, max_uses: uses, auto_approve: auto, networks: list, group_id: groupId === 0 ? null : groupId });
      createdWith = { ttl, uses, auto, group: groupId, nets: list };
      now = Date.now();
      showToast(t('asv.link.createdToast'));
      await loadLinks();
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      if (e instanceof ApiError && e.status === 422) formError = e.code ?? t('common.genericError');
      else showToast(t('common.genericError'));
    } finally {
      busy = false;
    }
  }
  async function copy(cmd: JoinCommand): Promise<void> {
    try {
      await navigator.clipboard.writeText(cmd.command);
      showToast(t('st.common.copied'));
    } catch {
      showToast(t('st.common.copyFailed'));
    }
  }
  async function revoke(link: JoinLink): Promise<void> {
    if (revoking[link.id]) return;
    if (!(await confirmAsk({ title: t('asv.link.revoke'), text: link.label, ok: t('asv.link.revoke'), danger: true }))) return;
    revoking[link.id] = true;
    try {
      await api.joinLinkRevoke(link.id);
      if (created?.id === link.id) created = null;
      showToast(t('asv.link.revoked'));
      await loadLinks();
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      showToast(t('common.genericError'));
    } finally {
      revoking[link.id] = false;
    }
  }
  const expiresText = (link: JoinLink): string => {
    const rest = link.expires_at - Math.floor(now / 1000);
    return rest <= 0 ? t('asv.link.expired') : t('asv.link.in', { t: fmtIn(rest) });
  };
  const usedText = (link: JoinLink): string => t('asv.link.usedOf', { n: link.uses, max: link.max_uses === 0 ? '∞' : link.max_uses });

  onMount(() => {
    void loadLinks();
    // the clock of the new link runs by the second, the list is asked for again less often
    const clock = setInterval(() => (now = Date.now()), 1000);
    const timer = setInterval(() => {
      if (active && !document.hidden) void loadLinks();
    }, POLL_MS);
    return () => {
      clearInterval(clock);
      clearInterval(timer);
    };
  });
</script>

<section class="asv-col">
  <div class="asv-head"><span class="asv-lbl">{t('asv.link.new')}</span></div>
  <div class="asv-fcard">
  <div class="asv-fb">
  <div class="fl"><span>{t('asv.link.ttl')}</span>
    <div class="seg full">{#each TTLS as v (v)}<button type="button" aria-pressed={ttl === v} onclick={() => (ttl = v)}>{t(`asv.link.ttl.${v}`)}</button>{/each}</div></div>
  <div class="fl"><span>{t('asv.link.uses')}</span>
    <div class="seg full">{#each USES as v (v)}<button type="button" aria-pressed={uses === v} title={v === 0 ? t('asv.link.uses.0') : undefined} onclick={() => (uses = v)}>{v === 0 ? '∞' : v}</button>{/each}</div></div>
  <div class="fl"><span>{t('asv.link.group')}</span><CustomSelect value={String(groupId)} options={groupOptions} onchange={(v) => (groupId = Number(v))} /></div>
  <label class="fl"><span>{t('asv.link.nets')}</span><span class="field"><input class="mono" bind:value={nets} placeholder={t('asv.link.netsPlaceholder')} spellcheck="false" autocomplete="off" oninput={() => (formError = '')} /></span></label>
  <div class="asv-switch">
    <span>{t('asv.link.auto')}</span><Hint text={t('asv.link.autoHint')} side="narrow" />
    <span class="grow"></span>
    <label class="sw"><input type="checkbox" role="switch" aria-label={t('asv.link.auto')} bind:checked={auto} /><i></i></label>
  </div>
  {#if formError}<div class="err" role="alert">{formError}</div>{/if}
  </div>
  <div class="asv-foot"><button class="btn primary wide" type="button" disabled={busy} onclick={() => void create()}><Icon name="link" size={14} />{t(created ? 'asv.link.again' : 'asv.link.create')}</button></div>
  </div>
</section>

<section class="asv-col right">
  <div class="asv-head">
    <span class="asv-lbl">{t(created ? 'asv.link.created' : 'asv.link.willBe')}</span>
    <span class="grow"></span>
    <div class="seg sm" aria-label={t('asv.link.platform')}>
      <button type="button" aria-pressed={platform === 'linux'} onclick={() => (platform = 'linux')}>Linux</button>
      <button type="button" aria-pressed={platform === 'windows'} onclick={() => (platform = 'windows')}>Windows</button>
      <button type="button" aria-pressed={platform === 'macos'} onclick={() => (platform = 'macos')}>macOS</button>
    </div>
  </div>

  <div class="asv-card">
    <div class="asv-term">
      <span class="asv-txt"><small>{t(created ? 'asv.link.leftLabel' : 'asv.link.willLast')}</small><b>{created ? (left > 0 ? (fmtClock(left) ?? fmtIn(left)) : t('asv.link.expired')) : t(`asv.link.ttl.${ttl}`)}</b></span>
      <span class="grow"></span>
      <Hint text={t('asv.link.onceHint')} side="left" />
    </div>
    <dl class="asv-dl">
      <dt>{t('asv.link.servers')}</dt><dd>{created ? t('asv.link.usedOf', { n: used, max: shown.uses === 0 ? '∞' : shown.uses }) : shown.uses === 0 ? t('asv.link.uses.0') : shown.uses}</dd>
      <dt>{t('asv.link.colMode')}</dt><dd>{t(shown.auto ? 'asv.link.modeAutoShort' : 'asv.link.byYou')}</dd>
      <dt>{t('asv.link.colGroup')}</dt><dd>{folderName}</dd>
      <dt>{t('asv.link.colNets')}</dt><dd class:mono={shown.nets.length > 0}>{shown.nets.length > 0 ? shown.nets.join(', ') : t('asv.link.netsAny')}</dd>
    </dl>
  </div>

  <div class="asv-group">
    {#each WAYS as way (way.kind)}
      {@const cmd = command(way.kind)}
      <div title={t(way.who)}>
        <span class="asv-tic"><Icon name={way.icon} size={17} /></span>
        <span class="asv-txt"><b>{t(way.title)}</b><small>{!created ? t(way.who) : cmd ? t('asv.link.via', { host: cmd.host }) : t('asv.link.noAddress')}</small></span>
        <button class="btn sm" class:flat={!(!created ? way.kind === 'external' : way.kind === first)} class:primary={!created ? way.kind === 'external' : way.kind === first} type="button" disabled={!cmd || left <= 0} aria-label={t('asv.link.copyOf', { name: t(way.title) })} onclick={() => cmd && void copy(cmd)}><Icon name="copy" size={14} />{t('st.common.copy')}</button>
      </div>
    {/each}
    {#if created}
      {@const pv = command(first)}
      {#if pv}<div class="asv-cmd"><code class="mono">{pv.command}</code><button class="btn flat sm icon" type="button" title={t('asv.link.copyOf', { name: t(first === 'external' ? 'asv.link.ext' : 'asv.link.loc') })} aria-label={t('asv.link.copyOf', { name: t(first === 'external' ? 'asv.link.ext' : 'asv.link.loc') })} onclick={() => void copy(pv)}><Icon name="copy" size={14} /></button></div>{/if}
    {/if}
  </div>
  <p class="asv-run dim">{t(platform === 'windows' ? 'asv.link.runWindows' : platform === 'macos' ? 'asv.link.runMac' : 'asv.link.runLinux')}{#if platform === 'windows'}<Hint text={t('asv.link.winHint')} side="left" />{:else if platform === 'macos'}<Hint text={t('asv.link.macHint')} side="left" />{/if}</p>

  <div class="asv-block">
    <div class="asv-head"><span class="asv-lbl">{t('asv.link.list')}</span></div>
    {#if links.length === 0}<p class="dim">{t('asv.link.listEmpty')}</p>
    {:else}
      <div class="asv-group">
        {#each links as link (link.id)}
          <div title={`${t('asv.link.colCreated')}: ${fmtDateTime(link.created_at)}`}>
            <Icon name="link" size={14} />
            <span class="asv-txt">
              <b><span class="mono">{link.label}</span> · {expiresText(link)}</b>
              <small title={link.used.map((u) => `${u.host} · ${fmtDateTime(u.at)}`).join('\n') || undefined}>{[usedText(link), t(link.auto_approve ? 'asv.link.modeAutoShort' : 'asv.link.modeManualShort'), link.networks.join(', '), link.group_name ?? '', link.used.map((u) => u.host).join(', ')].filter(Boolean).join(' · ')}</small>
            </span>
            <button class="btn flat sm icon danger" type="button" disabled={revoking[link.id]} title={t('asv.link.revoke')} aria-label={`${t('asv.link.revoke')} ${link.label}`} onclick={() => void revoke(link)}><Icon name="trash-2" size={14} /></button>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</section>

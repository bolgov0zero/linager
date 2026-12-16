<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount } from 'svelte';
  import { ApiError, serverApi2, type SecState, type ServerDetail } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import { errorText } from '../errors';
  import Icon from '../Icon.svelte';
  import { t, i18n } from '../i18n.svelte';
  import { barHeights, groupChecks, hintKey, issueCount, keyLabel, postureChecks, worstTone, type Check } from '../sec-util';
  import Modal from '../Modal.svelte';
  import F2bCard from './F2bCard.svelte';

  let { s }: { s: ServerDetail } = $props();

  let sec = $state<SecState | null>(null);
  let error = $state('');
  let note = $state<{ text: string; bad: boolean } | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;
  let banning = $state<string | null>(null);
  /** The dialog behind one of the four cards. */
  let panel = $state<'checks' | 'f2b' | 'attacks' | 'keys' | null>(null);
  let openKey = $state<SecState['keys'][number] | null>(null);
  let ending = $state('');

  const sid = $derived(s.id);
  const online = $derived(s.online);
  const unreachable = $derived(!online);

  async function load(): Promise<void> {
    try {
      sec = await serverApi2.security(sid);
      error = '';
    } catch (e) {
      error = errorText(e);
    }
  }
  onMount(() => {
    void load();
    const i = visibleInterval(() => void load(), 60_000); // the agent answers from a one minute cache
    return () => clearInterval(i);
  });

  function say(text: string, bad = false): void {
    note = { text, bad };
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), bad ? 8000 : 4000);
  }

  const checks = $derived(sec ? postureChecks(sec, s.sample) : []);
  const tone = $derived(worstTone(checks));
  const issues = $derived(issueCount(checks));
  const groups = $derived(groupChecks(checks));
  const verdict = $derived(issues === 0 ? t('sec.state.ok') : t(`sec.state.issues.${new Intl.PluralRules(i18n.locale).select(issues)}`, { n: issues }));
  const heights = $derived(sec ? barHeights(sec.failures.by_day) : []);
  const bannedIps = $derived(new Set((sec?.fail2ban.bans ?? []).map((b) => b.ip)));
  const canBan = $derived(!!sec && sec.fail2ban.installed && sec.fail2ban.active);
  const when = (n: number): string => new Date(n * 1000).toLocaleString(undefined, { day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });
  const method = (m: string): string => {
    const key = `sec.method.${m}`;
    const text = t(key);
    return text === key ? m : text;
  };
  function dayLabel(i: number, count: number): string {
    if (!sec) return '';
    return new Date((sec.generated_at - (count - 1 - i) * 86400) * 1000).toLocaleDateString(i18n.locale, { weekday: 'short' });
  }
  const mark = (c: Check): string => (c.tone === 'ok' ? 'circle-check' : c.tone === 'muted' ? 'info' : 'triangle-alert');

  async function ban(ip: string): Promise<void> {
    if (banning) return;
    banning = ip;
    try {
      await serverApi2.securityBan(sid, ip, 0);
      say(t('sec.f2b.banned.done', { ip }));
      await load();
    } catch (e) {
      say(errorText(e), true);
    } finally {
      banning = null;
    }
  }

  /** The checks that need attention, named on the card of the settings. */
  const wrong = $derived(checks.filter((c) => c.tone === 'crit' || c.tone === 'warn'));
  const bannedNow = $derived(sec?.fail2ban.bans.length ?? 0);
  const weakKeys = $derived((sec?.keys ?? []).filter((k) => k.weak).length);
  /** Users with more than one session get a button that ends all of them. */
  const many = $derived.by(() => {
    const counts = new Map<string, number>();
    for (const x of sec?.sessions ?? []) counts.set(x.user, (counts.get(x.user) ?? 0) + 1);
    return [...counts].filter(([, n]) => n > 1).map(([user, count]) => ({ user, count }));
  });

  async function end(target: { id: string; user: string; ip: string } | { user: string; count: number }): Promise<void> {
    const one = 'id' in target;
    const ok = await confirmAsk({
      title: t('sec.end'),
      text: `${one ? t('sec.end.confirm', { user: target.user, ip: target.ip || '—' }) : t('sec.end.confirmUser', { user: target.user, n: target.count })} ${t('sec.end.hint')}`,
      ok: t('sec.end'),
      danger: true,
    });
    if (!ok || ending) return;
    ending = one ? target.id : target.user;
    try {
      const res = await serverApi2.securityTerminate(sid, one ? { session: target.id } : { user: target.user });
      say(res.terminated.length > 1 ? t('sec.end.doneN', { n: res.terminated.length }) : t('sec.end.done'));
    } catch (e) {
      say(e instanceof ApiError && e.code === 'no such remote session' ? t('sec.end.gone') : t('sec.end.failed'), true);
    } finally {
      ending = '';
      await load();
    }
  }

  async function removeKey(k: SecState['keys'][number]): Promise<void> {
    if (!sec) return;
    const mine = sec.keys.filter((x) => x.user === k.user).length;
    const warn = mine > 1 ? '' : sec.ssh.password_auth === 'no' ? t('sec.keys.warnLockout', { user: k.user }) : t('sec.keys.warnLast', { user: k.user });
    const ok = await confirmAsk({ title: t('sec.keys.remove'), text: `${t('sec.keys.removeText', { fp: k.fingerprint, user: k.user })} ${warn} ${t('sec.keys.removeNote')}`.replace(/\s+/g, ' ').trim(), ok: t('sec.keys.removeGo'), danger: true });
    if (!ok) return;
    try {
      await serverApi2.securityKeyRemove(sid, { user: k.user, file: k.file, fingerprint: k.fingerprint });
      say(t('sec.keys.removed'));
      openKey = null;
      await load();
    } catch (e) {
      say(errorText(e), true);
    }
  }
</script>

{#snippet checkRows(list: Check[])}
  {#each list as c (c.id)}
    <div class="chk-row">
      <span class="{c.tone === 'crit' ? 'crit-t' : c.tone === 'warn' ? 'warn-t' : c.tone === 'ok' ? 'ok-t' : 'dim'}"><Icon name={mark(c)} size={15} /></span>
      <span style="width:190px">{t(c.label)}</span>
      <b style="font-weight:500">{t(c.value, c.vars)}</b>
      {#if hintKey(c)}<span class="hint">{t(hintKey(c)!)}</span>{/if}
    </div>
  {/each}
{/snippet}

{#if error && !sec}<div class="err">{error}</div>{:else if !sec}<p class="dim">{t('dash.loading')}</p>{:else}
  <div class="sp-fill security">
    {#if note}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}

    <div class="ptiles">
      <button class="ptile" type="button" onclick={() => (panel = 'checks')}>
        <span class="ptile-h"><Icon name="shield" size={14} />{t('sec.tile.settings')}</span>
        <span class="ptile-v" class:crit-t={tone === 'crit'} class:warn-t={tone === 'warn'}>{verdict}</span>
        <span class="ptile-s">{wrong.length ? wrong.slice(0, 3).map((c) => t(c.label)).join(', ') : t('sec.tile.settingsOk')}</span>
      </button>
      <button class="ptile" type="button" onclick={() => (panel = 'f2b')}>
        <span class="ptile-h"><Icon name="shield-check" size={14} />fail2ban</span>
        <span class="ptile-v"><span class="state"><span class="dot" class:warn={!sec.fail2ban.installed || !sec.fail2ban.active}></span>{!sec.fail2ban.installed ? t('sec.f2b.notInstalled') : sec.fail2ban.active ? t('sec.f2b.running') : t('sec.f2b.stoppedBadge')}</span></span>
        <span class="ptile-s">{canBan ? t('sec.tile.banned', { n: bannedNow }) : t('sec.tile.f2bOpen')}</span>
      </button>
      <button class="ptile" type="button" onclick={() => (panel = 'attacks')}>
        <span class="ptile-h"><Icon name="triangle-alert" size={14} />{t('sec.tile.attacks')}</span>
        <span class="ptile-v">{sec.failures.total.toLocaleString()}</span>
        <span class="ptile-s">{t('sec.tile.attacksSub', { days: sec.period_days, addresses: sec.failures.addresses })}</span>
      </button>
      <button class="ptile" type="button" onclick={() => (panel = 'keys')}>
        <span class="ptile-h"><Icon name="key-round" size={14} />{t('sec.keys')}</span>
        <span class="ptile-v">{sec.keys.length}</span>
        <span class="ptile-s" class:warn-t={weakKeys > 0}>{weakKeys ? t('sec.tile.weak', { n: weakKeys }) : t('sec.tile.noWeak')}</span>
      </button>
    </div>

    {#if sec.sessions.length}
      <div class="who-now" aria-label={t('sec.sessions')}>
        {#each sec.sessions as x (x.id)}
          <div class="sess"><span class="dot"></span><span class="two-l"><b>{x.user}</b><small>{['SSH', x.ip, x.since ? when(x.since) : ''].filter(Boolean).join(' · ')}</small></span>
            <button class="btn sm danger" type="button" disabled={!online || !!ending} onclick={() => void end(x)}>{t('sec.end')}</button></div>
        {/each}
        {#each many as m (m.user)}<button class="btn sm danger" type="button" disabled={!online || !!ending} onclick={() => void end(m)}>{t('sec.endAll', { user: m.user, n: m.count })}</button>{/each}
      </div>
    {:else}<p class="dim">{t('sec.sessions.none')}</p>{/if}

    <div class="box-h plain"><h4>{t('sec.logins')}</h4><span class="grow"></span><button class="btn flat sm icon" type="button" title={t('sp.refresh')} aria-label={t('sp.refresh')} onclick={load}><Icon name="refresh-cw" size={14} /></button></div>
    <div class="panel flush fill"><table class="tbl rows">
      <thead><tr><th style="width:180px">{t('sec.col.time')}</th><th>{t('sec.col.user')}</th><th style="width:180px">{t('sec.col.from')}</th><th style="width:130px">{t('sec.col.method')}</th><th style="width:320px">{t('sec.col.notes')}</th></tr></thead>
      <tbody>
        {#each sec.logins as l, i (i)}
          <tr><td class="dim">{when(l.time)}</td><td class="mono">{l.user}</td><td class="mono">{l.ip}</td><td>{method(l.method)}</td>
            <td>{#if l.prior_failures > 0}<span class="badge b-warn" title={t('sec.badge.priorHint')}>{t('sec.badge.prior', { n: l.prior_failures })}</span>{/if}</td></tr>
        {:else}<tr><td colspan="5" class="dim">{t('sec.logins.none')}</td></tr>{/each}
      </tbody>
    </table></div>
  </div>

  {#if panel === 'checks'}
    <Modal title={t('sec.tile.settings')} wide onclose={() => (panel = null)}>
      <div class="verdict"><span class="{tone === 'crit' ? 'crit-t' : tone === 'warn' ? 'warn-t' : 'ok-t'}"><Icon name={tone === 'ok' ? 'circle-check' : 'triangle-alert'} size={16} /></span>{verdict}</div>
      <div class="sh">SSH</div>
      <div>{@render checkRows(groups.ssh)}</div>
      {#if groups.system.length}<div class="sh">{t('sec.state.system')}</div><div>{@render checkRows(groups.system)}</div>{/if}
      {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (panel = null)}>{t('common.close')}</button>{/snippet}
    </Modal>
  {:else if panel === 'f2b'}
    <Modal title="fail2ban" wide onclose={() => (panel = null)}>
      <div class="in-dlg"><F2bCard serverId={sid} {sec} {unreachable} onchanged={load} /></div>
      {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (panel = null)}>{t('common.close')}</button>{/snippet}
    </Modal>
  {:else if panel === 'attacks'}
    <Modal title={t('sec.failures', { n: sec.period_days })} wide onclose={() => (panel = null)}>
      <p class="dim">{t('sec.failures.sub', { addresses: sec.failures.addresses, invalid: sec.failures.invalid_user_attempts })}</p>
      <div class="days" role="img" aria-label={t('sec.failures.byDay')}>
        {#each sec.failures.by_day as n, i (i)}<div title="{dayLabel(i, sec.failures.by_day.length)}: {n}"><span>{n === Math.max(...sec.failures.by_day) || i === sec.failures.by_day.length - 1 ? n : ''}</span><i style="height:{heights[i]}%"></i><span>{dayLabel(i, sec.failures.by_day.length)}</span></div>{/each}
      </div>
      {#if sec.failures.total === 0}<p class="dim">{t('sec.failures.none')}</p>{:else}
        <div class="tw panel flush bare-gap"><table class="tbl rows">
          <thead><tr><th>{t('sec.col.ip')}</th><th class="r" style="width:100px">{t('sec.col.attempts')}</th><th class="r" style="width:90px">{t('sec.col.usersTried')}</th><th style="width:170px">{t('sec.col.last')}</th>{#if canBan}<th style="width:140px"></th>{/if}</tr></thead>
          <tbody>
            {#each sec.failures.top_ips as r (r.ip)}
              <tr><td class="mono">{r.ip}</td><td class="mono r">{r.count.toLocaleString()}</td><td class="mono r">{r.users}</td><td class="dim">{when(r.last)}</td>
                {#if canBan}<td class="end">{#if bannedIps.has(r.ip)}<span class="badge b-crit">{t('sec.f2b.bannedPill')}</span>{:else if r.ip !== sec.self_ip}<button class="btn flat sm icon dng" type="button" disabled={unreachable || banning !== null} onclick={() => ban(r.ip)} title={t('sec.f2b.ban')} aria-label={t('sec.f2b.ban')}><Icon name="lock" size={14} /></button>{/if}</td>{/if}</tr>
            {/each}
          </tbody>
        </table></div>
        <div class="tw panel flush bare-gap"><table class="tbl rows">
          <thead><tr><th>{t('sec.col.user')}</th><th class="r" style="width:110px">{t('sec.col.attempts')}</th><th style="width:210px"></th></tr></thead>
          <tbody>{#each sec.failures.top_users as r (r.user)}<tr><td class="mono">{r.user || '—'}</td><td class="mono r">{r.count.toLocaleString()}</td><td>{#if r.invalid}<span class="badge b-mute">{t('sec.badge.noUser')}</span>{/if}</td></tr>{/each}</tbody>
        </table></div>
      {/if}
      {#if note}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}
      {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (panel = null)}>{t('common.close')}</button>{/snippet}
    </Modal>
  {:else if panel === 'keys'}
    <Modal title={t('sec.keys')} wide onclose={() => (panel = null)}>
      <p class="dim">{t('sec.keys.hint')}</p>
      {#if sec.keys.length === 0}<p class="dim">{t('sec.keys.none')}</p>{:else}
        <div class="tw panel flush bare-gap"><table class="tbl rows tall">
          <thead><tr><th style="width:130px">{t('sec.col.user')}</th><th style="width:170px">{t('sec.col.keyType')}</th><th>{t('sec.col.fingerprint')}</th><th style="width:160px">{t('sec.col.fileChanged')}</th><th style="width:40px"></th></tr></thead>
          <tbody>{#each sec.keys as k, i (i)}
            <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
            <tr data-row tabindex="0" onclick={() => (openKey = k)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), (openKey = k))}>
              <td class="mono"><b>{k.user}</b></td>
              <td>{keyLabel(k.type, k.bits)}{#if k.weak}<span class="badge b-crit mini">{t('sec.badge.weak')}</span>{/if}{#if k.restricted}<span class="badge b-mute mini">{t('sec.badge.restricted')}</span>{/if}</td>
              <td><span class="two-l"><span class="mono" title={k.fingerprint}>{k.fingerprint}</span><small>{k.comment || '—'}</small></span></td>
              <td class="dim">{k.mtime ? when(k.mtime) : '—'}</td>
              <td class="end go"><Icon name="chevron-right" size={14} /></td></tr>
          {/each}</tbody>
        </table></div>
      {/if}
      {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (panel = null)}>{t('common.close')}</button>{/snippet}
    </Modal>
  {/if}

  {#if openKey}
    {@const k = openKey}
    <Modal title={t('sec.keys.of', { user: k.user })} onclose={() => (openKey = null)}>
      <dl class="d-kv">
        <dt>{t('sec.col.keyType')}</dt><dd>{keyLabel(k.type, k.bits)}{#if k.weak} <span class="badge b-crit">{t('sec.badge.weak')}</span>{/if}{#if k.restricted} <span class="badge b-mute">{t('sec.badge.restricted')}</span>{/if}</dd>
        <dt>{t('sec.col.comment')}</dt><dd>{k.comment || '—'}</dd>
        <dt>{t('sec.col.fileChanged')}</dt><dd>{k.mtime ? when(k.mtime) : '—'}</dd>
        <dt>{t('sec.keys.file')}</dt><dd class="mono">{k.file}</dd>
      </dl>
      <div class="d-sec"><h5>{t('sec.col.fingerprint')}</h5><div class="d-code">{k.fingerprint}</div></div>
      {#snippet foot()}<span class="spacer"></span><button class="btn danger" type="button" disabled={unreachable} onclick={() => void removeKey(k)}><Icon name="trash-2" size={14} />{t('sec.keys.remove')}</button>{/snippet}
    </Modal>
  {/if}
{/if}

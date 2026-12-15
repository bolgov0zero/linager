<script lang="ts">
  import { onDestroy } from 'svelte';
  import { api as rawApi, ApiError, forServer, getActiveServer, type Group, type SSHState } from '../api';
  import CustomSelect from '../CustomSelect.svelte';
  import Icon from '../Icon.svelte';
  import Hint from './Hint.svelte';
  import { folderOptions } from '../folders';
  import { isUnauthorized } from '../errors';
  import { t } from '../i18n.svelte';
  import Fold from '../settings/Fold.svelte';
  import { showToast } from '../toast';
  import StageList, { type Stage } from './StageList.svelte';
  import { CHECK_IDS, failureCode, failureText, gateList, gateStr, isBlockedHost, pluralKey, sshStages } from './ssh';

  let { groups, onopen, onadded, onauthlost, linager = getActiveServer() }: {
    groups: Group[];
    /** The Linager server the machine is installed for. */
    linager?: string;
    /** Open the page of the new server (the dialog closes). */
    onopen: (name: string) => void;
    /** A server was installed: the dashboard may have changed. */
    onadded: () => void;
    onauthlost: () => void;
  } = $props();
  // svelte-ignore state_referenced_locally
  const api = forServer(linager, rawApi);

  const FAST_MS = 700;
  const SLOW_MS = 2000;
  const OTHER = '';

  // The form. The secrets (password, key, passphrase, sudo password) exist only in this component: they are not put in a URL,
  // a log or the storage of the window, and they are wiped when the install is over or the dialog closes.
  let host = $state('');
  let port = $state('22');
  let login = $state('');
  let auth = $state<'password' | 'key'>('password');
  let password = $state('');
  let key = $state('');
  let passphrase = $state('');
  let groupId = $state(0);

  let view = $state<'form' | 'session'>('form');
  let starting = $state(false);
  let startError = $state('');
  let st = $state<SSHState | null>(null);
  let expired = $state(false);
  let gateBusy = $state(false);

  // The answers to the gates.
  let sudoPw = $state('');
  let addrPick = $state(OTHER);
  let addrOther = $state('');
  let reinstallOk = $state(false);

  let logOpen = $state(false);
  let logEl = $state<HTMLElement | undefined>(undefined);

  let sessionId: string | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let alive = true;

  const blocked = $derived(isBlockedHost(host));
  const portNum = $derived(Number(port));
  const portOk = $derived(Number.isInteger(portNum) && portNum >= 1 && portNum <= 65535);
  const canCheck = $derived(!blocked && !starting && host.trim() !== '' && login.trim() !== '' && portOk && (auth === 'password' ? password !== '' : key.trim() !== ''));
  const groupOptions = $derived(folderOptions(groups, t('asv.group.none')));

  const phase = $derived(st?.phase);
  const installing = $derived(phase === 'installing' || phase === 'done' || phase === 'install_failed');
  /** Before a check starts the column shows what will be checked. */
  const stages = $derived<Stage[]>(st ? sshStages(st, installing) : CHECK_IDS.map((id) => ({ id, state: 'pending', name: t(`asv.ssh.step.${id}`) })));
  const done = $derived(st ? stages.filter((x) => x.state === 'done' || x.state === 'warn').length : 0);
  const gate = $derived(st?.gate);
  const failure = $derived(st ? failureCode(st) : { code: '', detail: '' });
  const newName = $derived(st?.new_name ?? '');
  const logLines = $derived(st?.log ?? []);
  const logTotal = $derived(Math.max(st?.log_total ?? 0, logLines.length));

  const candidates = $derived(gateList(gate, 'candidates'));
  const addrOptions = $derived([...candidates.map((c) => ({ v: c, t: c })), { v: OTHER, t: t('asv.ssh.gate.addrOther') }]);
  const addrValue = $derived(addrPick === OTHER ? addrOther.trim() : addrPick);

  function wipeSecrets(): void {
    password = '';
    key = '';
    passphrase = '';
    sudoPw = '';
  }
  function stopPolling(): void {
    clearTimeout(timer);
    timer = undefined;
  }
  function schedule(ms: number): void {
    stopPolling();
    if (!alive || !sessionId) return;
    timer = setTimeout(() => void poll(), ms);
  }
  /** Forget the session: stop polling and tell the server to drop it (and the secrets it holds). */
  function closeSession(): void {
    stopPolling();
    const id = sessionId;
    sessionId = null;
    st = null;
    if (id) void api.sshClose(id).catch(() => {});
  }
  function gotExpired(): void {
    stopPolling();
    sessionId = null;
    st = null;
    expired = true;
    view = 'form';
  }
  function apply(next: SSHState): void {
    st = next;
    if (next.phase === 'done' || next.phase === 'closed') wipeSecrets();
    if (next.phase === 'done') {
      showToast(t('asv.ssh.doneToast', { name: next.new_name ?? next.host }));
      onadded();
    }
    if (next.phase === 'install_failed') logOpen = true;
    if (next.phase === 'done' || next.phase === 'install_failed' || next.phase === 'closed') {
      stopPolling();
      return;
    }
    schedule(next.phase === 'checking' || next.phase === 'installing' ? FAST_MS : SLOW_MS);
  }
  function onError(e: unknown): void {
    if (isUnauthorized(e)) onauthlost();
    else if (e instanceof ApiError && e.status === 404) gotExpired();
    else if (e instanceof ApiError && e.status === 409) schedule(0);
    else {
      showToast(t('common.genericError'));
      schedule(SLOW_MS);
    }
  }
  async function poll(): Promise<void> {
    const id = sessionId;
    if (!id) return;
    try {
      const next = await api.sshState(id);
      if (id === sessionId) apply(next);
    } catch (e) {
      if (id === sessionId) onError(e);
    }
  }
  async function start(): Promise<void> {
    if (!canCheck) return;
    starting = true;
    startError = '';
    expired = false;
    try {
      const res = await api.sshStart({ host: host.trim(), port: portNum, login: login.trim(), auth, password: auth === 'password' ? password : '', key: auth === 'key' ? key : '', passphrase: auth === 'key' ? passphrase : '', group_id: groupId === 0 ? null : groupId });
      sessionId = res.id;
      st = null;
      sudoPw = '';
      logOpen = false;
      view = 'session';
      schedule(0);
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
      else if (e instanceof ApiError && e.status === 429) startError = t('asv.ssh.tooMany');
      else if (e instanceof ApiError && e.status === 422) startError = e.code ?? t('asv.ssh.startFailed');
      else startError = t('asv.ssh.startFailed');
    } finally {
      starting = false;
    }
  }
  async function answer(accept: boolean, extra: { password?: string; address?: string } = {}): Promise<void> {
    const id = sessionId;
    const g = st?.gate;
    if (!id || !g || gateBusy) return;
    gateBusy = true;
    try {
      const next = await api.sshAnswer(id, { gate: g.kind, accept, ...extra });
      sudoPw = '';
      if (id === sessionId) apply(next);
    } catch (e) {
      if (id === sessionId) onError(e);
    } finally {
      gateBusy = false;
    }
  }
  async function install(): Promise<void> {
    const id = sessionId;
    if (!id || gateBusy) return;
    gateBusy = true;
    try {
      const next = await api.sshInstall(id);
      if (id === sessionId) apply(next);
    } catch (e) {
      if (id === sessionId) onError(e);
    } finally {
      gateBusy = false;
    }
  }
  /** Back to the form with what was typed (the session is dropped on the server). */
  function edit(): void {
    closeSession();
    view = 'form';
  }
  async function recheck(): Promise<void> {
    closeSession();
    view = 'form';
    await start();
  }
  /** "Add another": a clean form; nothing secret stays. */
  function again(): void {
    closeSession();
    wipeSecrets();
    host = '';
    view = 'form';
  }

  // A new question starts with empty answers; the sudo password of the SSH login is the first thing to try.
  let seenGate = '';
  $effect(() => {
    const kind = gate?.kind ?? '';
    const retry = gate?.data?.retry === true;
    const sig = `${kind}:${gateList(gate, 'candidates').join(',')}:${retry}`;
    if (sig === seenGate) return;
    seenGate = sig;
    sudoPw = kind === 'sudo' && !retry && auth === 'password' ? password : '';
    addrPick = candidates[0] ?? OTHER;
    addrOther = '';
    reinstallOk = false;
  });
  // The output stays scrolled to its end.
  $effect(() => {
    void logLines.length;
    void logOpen;
    if (logOpen && logEl) logEl.scrollTop = logEl.scrollHeight;
  });
  onDestroy(() => {
    alive = false;
    stopPolling();
    const id = sessionId;
    sessionId = null;
    if (id) void api.sshClose(id).catch(() => {});
    wipeSecrets();
  });
</script>

<form class="asv-col" autocomplete="off" onsubmit={(e) => { e.preventDefault(); void start(); }}>
  <div class="asv-head"><span class="asv-lbl">{t('asv.ssh.where')}</span></div>
  <div class="asv-fcard">
  <div class="asv-fb">
  {#if expired}<p class="warnbox warn">{t('asv.ssh.expired')}</p>{/if}
  <fieldset class="asv-fields" disabled={view === 'session'}>
    <div class="asv-two">
      <label class="fl"><span>{t('asv.ssh.host')}</span><span class="field"><input class="mono" bind:value={host} spellcheck="false" autocomplete="off" autocapitalize="off" /></span></label>
      <label class="fl"><span>{t('asv.ssh.port')}</span><span class="field"><input class="mono" bind:value={port} inputmode="numeric" autocomplete="off" /></span></label>
    </div>
    {#if blocked}<p class="critt">{t('asv.ssh.blocked')}</p>{/if}
    <label class="fl"><span>{t('asv.ssh.login')}</span><span class="field"><input class="mono" bind:value={login} spellcheck="false" autocomplete="off" autocapitalize="off" /></span></label>
    <div class="fl"><span class="asv-cap">{t('asv.ssh.auth')}<Hint text={t('asv.ssh.secrets')} side="narrow" /></span>
      <div class="seg full">
        <button type="button" aria-pressed={auth === 'password'} onclick={() => (auth = 'password')}><Icon name="lock" size={13} />{t('asv.ssh.authPassword')}</button>
        <button type="button" aria-pressed={auth === 'key'} onclick={() => (auth = 'key')}><Icon name="key-round" size={13} />{t('asv.ssh.authKey')}</button>
      </div></div>
    {#if auth === 'password'}
      <label class="fl"><span>{t('asv.ssh.password')}</span><span class="field"><input class="mono" type="password" bind:value={password} autocomplete="new-password" /></span></label>
    {:else}
      <label class="fl"><span>{t('asv.ssh.key')}</span><textarea class="mono area" rows="4" bind:value={key} placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" spellcheck="false" autocomplete="off"></textarea></label>
      <label class="fl"><span>{t('asv.ssh.passphrase')}</span><span class="field"><input class="mono" type="password" bind:value={passphrase} autocomplete="new-password" /></span></label>
    {/if}
    <div class="fl"><span>{t('asv.ssh.group')}</span><CustomSelect value={String(groupId)} options={groupOptions} onchange={(v) => (groupId = Number(v))} /></div>
  </fieldset>
  {#if startError}<div class="err" role="alert">{startError}</div>{/if}
  </div>
  <div class="asv-foot"><button class="btn primary wide" type="submit" disabled={view === 'session' || !canCheck}>{t('asv.ssh.check')}<Icon name="arrow-right" size={14} /></button></div>
  </div>
</form>

<section class="asv-col right">
  <div class="asv-head">
    <span class="asv-lbl">{t(view === 'form' ? 'asv.ssh.plan' : installing ? 'asv.ssh.installing' : 'asv.ssh.checking')}</span>
    <span class="grow"></span>
    {#if st}<span class="dim mono">{t('asv.ssh.note.of', { done, total: stages.length })}</span>{/if}
  </div>
  <div class="bar lv-ok asv-progress"><i style="width:{st && stages.length ? Math.round((done / stages.length) * 100) : 0}%"></i></div>
  {#if view === 'session' && !st}<p class="dim">{t('asv.ssh.starting')}</p>{/if}
  <StageList {stages} nowMs={st?.now_ms ?? 0} label={t(installing ? 'asv.ssh.stagesInstall' : 'asv.ssh.stagesCheck')} />

  {#if view === 'session' && st}
    {#if gate?.kind === 'hostkey'}
      <div class="asv-gate">
        <div class="asv-gh"><Icon name="key-round" size={16} /><b>{t('asv.ssh.gate.hostkeyTitle')}</b><span class="grow"></span><Hint text={t('asv.ssh.gate.hostkeyWarn')} side="left" /></div>
        <div class="asv-gb"><p>{t('asv.ssh.gate.hostkeyText', { type: gateStr(gate, 'type') })}</p><p class="mono asv-fp">{gateStr(gate, 'fingerprint')}</p></div>
        <div class="asv-foot asv-act">
          <button class="btn" type="button" disabled={gateBusy} onclick={() => void answer(false)}>{t('asv.ssh.gate.cancel')}</button>
          <button class="btn primary" type="button" disabled={gateBusy} onclick={() => void answer(true)}>{t('asv.ssh.gate.trust')}</button>
        </div>
      </div>
    {:else if gate?.kind === 'sudo'}
      <form class="asv-gate" onsubmit={(e) => { e.preventDefault(); if (sudoPw) void answer(true, { password: sudoPw }); }}>
        <div class="asv-gh"><Icon name="lock" size={16} /><b>{t('asv.ssh.gate.sudoTitle')}</b></div>
        <div class="asv-gb">
          <p>{t('asv.ssh.gate.sudoText', { login: st.login })}</p>
          {#if gate.data?.retry === true}<p class="critt">{t('asv.ssh.gate.sudoRetry')}</p>{/if}
          <label class="fl"><span>{t('asv.ssh.gate.sudoField')}</span><span class="field"><input class="mono" type="password" bind:value={sudoPw} autocomplete="new-password" /></span></label>
          <button type="submit" hidden aria-hidden="true" tabindex="-1"></button>
        </div>
        <div class="asv-foot asv-act">
          <button class="btn" type="button" disabled={gateBusy} onclick={() => void answer(false)}>{t('asv.ssh.gate.cancel')}</button>
          <button class="btn primary" type="button" disabled={gateBusy || !sudoPw} onclick={() => void answer(true, { password: sudoPw })}>{t('asv.ssh.gate.continue')}</button>
        </div>
      </form>
    {:else if gate?.kind === 'address'}
      <div class="asv-gate">
        <div class="asv-gh"><Icon name="network" size={16} /><b>{t('asv.ssh.gate.addrTitle')}</b></div>
        <div class="asv-gb">
          <p>{t('asv.ssh.gate.addrText', { port: gateStr(gate, 'port') })}</p>
          <CustomSelect value={addrPick} options={addrOptions} onchange={(v) => (addrPick = v)} />
          {#if addrPick === OTHER}<span class="field"><input class="mono" bind:value={addrOther} placeholder={t('asv.ssh.gate.addrPlaceholder')} spellcheck="false" autocomplete="off" aria-label={t('asv.ssh.gate.addrOther')} /></span>{/if}
        </div>
        <div class="asv-foot asv-act">
          <button class="btn" type="button" disabled={gateBusy} onclick={() => void answer(false)}>{t('asv.ssh.gate.cancel')}</button>
          <button class="btn primary" type="button" disabled={gateBusy || !addrValue} onclick={() => void answer(true, { address: addrValue })}>{t('asv.ssh.gate.retry')}</button>
        </div>
      </div>
    {:else if gate?.kind === 'reinstall'}
      <div class="asv-gate">
        <div class="asv-gh"><Icon name="triangle-alert" size={16} /><b>{t('asv.ssh.gate.reinstallTitle')}</b></div>
        <div class="asv-gb">
          <p>{t('asv.ssh.gate.reinstallText')}</p>
          <label class="ck"><input type="checkbox" bind:checked={reinstallOk} />{t('asv.ssh.gate.reinstallCheck')}</label>
        </div>
        <div class="asv-foot asv-act">
          <button class="btn" type="button" disabled={gateBusy} onclick={() => void answer(false)}>{t('asv.ssh.gate.cancel')}</button>
          <button class="btn primary" type="button" disabled={gateBusy || !reinstallOk} onclick={() => void answer(true)}>{t('asv.ssh.gate.continue')}</button>
        </div>
      </div>
    {/if}

    {#if phase === 'ready'}
      <div class="asv-card">
        <div class="asv-ct"><Icon name="circle-check" size={16} /><b>{t('asv.ssh.ready')}</b></div>
        <dl class="asv-dl">
          <dt>{t('asv.ssh.readyHost')}</dt><dd class="mono">{st.login}@{st.host}:{st.port}</dd>
          {#if st.server}<dt>{t('asv.ssh.readyAgent')}</dt><dd class="mono">{st.server}</dd>{/if}
          {#if st.mode}<dt>{t('asv.ssh.readyRights')}</dt><dd>{t(`asv.ssh.mode.${st.mode}`)}</dd>{/if}
          <dt>{t('asv.ssh.readyApprove')}</dt><dd>{t('asv.ssh.readyApproveText')}</dd>
          <dt>{t('asv.ssh.readyName')}</dt><dd>{t('asv.ssh.readyNameText')}</dd>
        </dl>
      </div>
      <div class="asv-foot asv-act">
        <button class="btn" type="button" onclick={edit}>{t('asv.ssh.edit')}</button>
        <button class="btn primary" type="button" disabled={gateBusy} onclick={() => void install()}>{t('asv.ssh.install')}</button>
      </div>
    {:else if phase === 'check_failed' || phase === 'install_failed'}
      <div class="asv-note crit" role="alert"><Icon name="triangle-alert" size={16} /><span class="asv-txt"><b>{t(phase === 'check_failed' ? 'asv.ssh.checkFailed' : 'asv.ssh.installFailed')}</b><span>{failureText(failure.code, auth, { login: st.login, detail: failure.detail, server: st.server ?? '' })}</span></span></div>
    {:else if phase === 'done'}
      <div class="asv-note ok"><Icon name="circle-check" size={16} /><span class="asv-txt"><b>{t('asv.ssh.done', { name: st.new_name ?? st.host })}</b><span>{t('asv.ssh.doneText')}</span></span></div>
    {:else if phase === 'closed'}
      <p class="warnbox warn">{t('asv.ssh.expired')}</p>
    {/if}

    {#if installing}
      <Fold title={t('asv.ssh.log')} meta={t(`asv.ssh.logLines.${pluralKey(logTotal, 'ru')}`, { n: logTotal })} bind:open={logOpen}>
        {#if logTotal > logLines.length}<p class="dim">{t('asv.ssh.logTrimmed', { total: logTotal })}</p>{/if}
        <pre class="json mono sshlog" bind:this={logEl}>{#each logLines as line, i (i)}<span class:cmdl={line.startsWith('$ ')}>{line}{'\n'}</span>{/each}</pre>
      </Fold>
    {/if}

    {#if phase === 'checking' && !gate}
      <div class="asv-foot asv-act"><button class="btn" type="button" onclick={edit}>{t('asv.ssh.gate.cancel')}</button></div>
    {:else if phase === 'check_failed'}
      <div class="asv-foot asv-act"><button class="btn" type="button" onclick={edit}>{t('asv.ssh.edit')}</button><button class="btn primary" type="button" onclick={() => void recheck()}>{t('asv.ssh.recheck')}</button></div>
    {:else if phase === 'install_failed'}
      <div class="asv-foot asv-act"><button class="btn" type="button" onclick={edit}>{t('asv.ssh.edit')}</button><button class="btn primary" type="button" onclick={() => void recheck()}>{t('asv.ssh.retryAll')}</button></div>
    {:else if phase === 'done'}
      <div class="asv-foot asv-act"><button class="btn" type="button" onclick={again}>{t('asv.ssh.again')}</button>{#if newName}<button class="btn primary" type="button" onclick={() => onopen(newName)}>{t('asv.ssh.open')}</button>{/if}</div>
    {:else if phase === 'closed'}
      <div class="asv-foot asv-act"><button class="btn" type="button" onclick={edit}>{t('asv.ssh.edit')}</button></div>
    {/if}
  {/if}
</section>

<script lang="ts">
  import ServersBlock from './ServersBlock.svelte';
  import SetHead from './SetHead.svelte';
  import UpdRunLine from './UpdRunLine.svelte';
  import { i18n, t } from '../i18n.svelte';
  import { fmtBytes } from '../status';
  import { autoCheck, checkUpdate, githubToken, installUpdate, setAutoCheck, setChannel, startAutoCheck, upd, updateBusy } from '../update.svelte';
  import { onMount } from 'svelte';
  import { native } from '../native';
  import { look, setOsIcons, setTagMarks } from '../look.svelte';

  let auto = $state(autoCheck());
  /** The release notes and the token field are folded until asked for: the page keeps to what is needed every time. */
  let notesOpen = $state(false);
  let tokenOpen = $state(false);
  const info = $derived(upd.info);
  const channels = $derived([{ v: 'stable', t: t('set.upd.ch.stable') }, { v: 'beta', t: t('set.upd.ch.beta') }]);
  function pickChannel(v: string): void {
    setChannel(v as 'stable' | 'beta');
    if (upd.info) upd.info = { ...upd.info, channel: v, newer: false, latest: undefined };
    void checkUpdate();
  }
  // The progress of an update is a line inside the block, the same as for the server: filled while it downloads, running while it installs
  // and restarts. The line under the version says what is going on.
  const phase = $derived(upd.status.phase);
  const busy = $derived(updateBusy());
  let since = $state(0);
  $effect(() => {
    if (busy) {
      if (!since) since = Date.now();
    } else since = 0;
  });
  const lineLabel = $derived(phase === 'downloading' ? t('set.upd.line.downloading') : phase === 'installing' ? t('set.upd.line.installing') : t('set.upd.line.restarting'));
  const sizeText = $derived(info?.size ? fmtBytes(info.size) : '');
  const phaseSub = $derived(
    phase === 'downloading' ? t('set.upd.sub.downloading', { version: upd.status.version ?? info?.latest ?? '' }) : phase === 'installing' ? t('set.upd.sub.installing') : phase === 'restarting' ? t('set.upd.sub.restarting') : '',
  );
  /** What went wrong with the last check: the limit of GitHub (with the time it ends), or no connection. */
  const failText = $derived.by(() => {
    const p = upd.problem;
    if (p?.kind === 'rate_limited') {
      const when = p.retryAt ? new Date(p.retryAt * 1000).toLocaleTimeString(i18n.locale === 'ru' ? 'ru-RU' : 'en-GB', { hour: '2-digit', minute: '2-digit' }) : '';
      return when ? t('set.upd.rateLimitedAt', { time: when }) : t('set.upd.rateLimited');
    }
    return t('set.upd.checkFailed');
  });
  const checkedText = $derived(
    info?.supported && info.checked_at ? t('set.upd.checkedAt', { time: new Date(info.checked_at * 1000).toLocaleString(i18n.locale === 'ru' ? 'ru-RU' : 'en-GB', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' }) }) : '',
  );
  const reason = $derived(info?.reason === 'headless' ? t('set.upd.headless') : info?.reason === 'dev' ? t('set.upd.dev') : '');
  // this window has its own page: it reads what is known and asks again
  // the GitHub token of the checks (optional): with it the limit of GitHub is 5000 requests an hour for the token, not 60 for the address
  let tokenSet = $state(false);
  let tokenDraft = $state('');
  let tokenBusy = $state(false);
  let tokenError = $state('');
  async function saveToken(): Promise<void> {
    if (!tokenDraft.trim() || tokenBusy) return;
    tokenBusy = true;
    tokenError = '';
    const code = await githubToken.set(tokenDraft.trim());
    tokenBusy = false;
    if (code) {
      tokenError = t(code === 'invalid_token' ? 'set.upd.token.invalid' : code === 'bad_token' ? 'set.upd.token.bad' : 'set.upd.token.network');
      return;
    }
    tokenSet = true;
    tokenDraft = '';
    void checkUpdate();
  }
  async function clearToken(): Promise<void> {
    await githubToken.clear();
    tokenSet = false;
  }
  let login = $state<{ supported: boolean; enabled: boolean } | null>(null);
  let loginBusy = $state(false);
  async function setLogin(on: boolean): Promise<void> {
    loginBusy = true;
    try {
      login = await native.autostartSet(on);
    } catch {
      login = login ? { ...login } : login; // the box goes back to what it was
    } finally {
      loginBusy = false;
    }
  }
  onMount(() => {
    void githubToken.get().then((v) => (tokenSet = v)).catch(() => undefined);
    void native.autostartGet().then((r) => (login = r)).catch(() => undefined);
    const stop = startAutoCheck();
    return stop;
  });
</script>

<div class="set-sec app">
  <SetHead title={t('st.settings.section.app')} lead={t('st.settings.lead.app')} />
<section>
  <h4 class="gr-t">{t('set.upd.title')}</h4>
  <div class="pf-list">
    <div class="pfr gr srv-head">
      <span class="gr-l">
        <span class="mono gr-ver">{info?.current ?? '—'}{#if info?.supported && info.newer}<span class="dim gr-arr">→</span><span class="gr-new">{info.latest ?? ''}</span>{/if}</span>
        {#if reason}<small>{reason}</small>
        {:else if busy}<small>{phaseSub}</small>
        {:else if phase === 'error'}<small class="gr-bad" role="alert">{t('set.upd.failed')}</small>
        {:else if upd.failed}<small class="gr-bad" role="alert">{failText}</small>
        {:else if info?.supported}<small class="srv-facts">{#if info.newer}<span>{t('set.upd.newVersion')}</span>{/if}{#if checkedText}<span>{checkedText}</span>{/if}</small>{/if}
      </span>
      {#if info?.supported}
        <span class="srv-act">
          {#if busy}
            <button class="btn flat sm" type="button" disabled>{t('st.upd.srv.check')}</button>
            <button class="btn sm primary" type="button" disabled><span class="spin"><i></i><i></i></span>{phase === 'restarting' ? t('st.upd.srv.restartingBtn') : t('st.upd.srv.updating')}</button>
          {:else}
            {#if !info.newer && info.checked_at && !upd.failed}<span class="badge b-ok">{t('st.upd.srv.current')}</span>{/if}
            {#if info.newer && info.notes?.length}<button class="linkbtn" type="button" aria-expanded={notesOpen} onclick={() => (notesOpen = !notesOpen)}>{t('set.upd.whatsNew')}</button>{/if}
            <button class="btn flat sm" type="button" disabled={upd.checking} onclick={checkUpdate}>{upd.checking ? t('st.upd.srv.checking') : t('st.upd.srv.check')}</button>
            {#if info.newer}<button class="btn sm primary" type="button" onclick={installUpdate}>{phase === 'error' ? t('st.upd.srv.retry') : t('st.upd.srv.updateShort')}</button>{/if}
          {/if}
        </span>
      {/if}
    </div>
    {#if busy}<UpdRunLine label={lineLabel} pct={phase === 'downloading' ? upd.status.pct : null} warn={phase === 'restarting'} tail={phase === 'downloading' ? sizeText : ''} since={phase === 'downloading' ? 0 : since} />{/if}
    {#if phase === 'error'}<div class="err" role="alert">{t('set.upd.failed')}: {upd.status.error}</div>{/if}
    {#if notesOpen && info?.newer && info.notes?.length}<ul class="upd-notes gr-notes">{#each info.notes as n (n)}<li>{n}</li>{/each}</ul>{/if}
    {#if info?.supported}
      <div class="kvg" class:lock={busy}>
        <div>
          <small>{t('set.upd.channel')}</small>
          <span class="seg" role="radiogroup" aria-label={t('set.upd.channel')}>
            {#each channels as c (c.v)}<button type="button" role="radio" aria-checked={info.channel === c.v} class:on={info.channel === c.v} disabled={busy} onclick={() => info.channel !== c.v && pickChannel(c.v)}>{c.t}</button>{/each}
          </span>
        </div>
        <div>
          <small>{t('set.upd.size')}</small>
          <b>{sizeText || '—'}</b>
        </div>
        <div>
          <small>{t('set.upd.after')}</small>
          <b>{t('set.upd.afterRestart')}</b>
        </div>
      </div>
      <label class="pfr gr" class:lock={busy}>
        <span class="gr-l"><b>{t('set.upd.autoShort2')}</b><small>{t('set.upd.autoSub')}</small></span>
        <span class="grow"></span>
        <input type="checkbox" bind:checked={auto} onchange={() => setAutoCheck(auto)} />
      </label>
      <div class="pfr gr" class:lock={busy}>
        <span class="gr-l"><b>{t('set.upd.token.title')}</b><small>{t('set.upd.token.sub')}</small></span>
        <span class="grow"></span>
        {#if tokenSet}<small class="ok-t">{t('set.upd.token.isSet')}</small>{/if}
        <button class="btn sm" type="button" aria-expanded={tokenOpen} onclick={() => (tokenOpen = !tokenOpen)}>{tokenOpen ? t('common.cancel') : tokenSet ? t('set.upd.token.change') : t('set.upd.token.add')}</button>
      </div>
      {#if tokenOpen}
        <div class="gr-more">
          <form class="row" autocomplete="off" onsubmit={(e) => { e.preventDefault(); void saveToken(); }}>
            <span class="field grow"><input type="password" autocomplete="off" spellcheck="false" placeholder="github_pat_…" aria-label={t('set.upd.token.title')} bind:value={tokenDraft} oninput={() => (tokenError = '')} /></span>
            <button class="btn sm primary" type="submit" disabled={tokenBusy || !tokenDraft.trim()}>{t('common.save')}</button>
            {#if tokenSet}<button class="btn sm danger" type="button" onclick={clearToken}>{t('set.upd.token.remove')}</button>{/if}
          </form>
          <p class="dim">{t('set.upd.tipToken')}</p>
          {#if tokenError}<div class="err" role="alert">{tokenError}</div>{/if}
        </div>
      {/if}
    {/if}
  </div>
</section>

<section>
  <h4 class="gr-t">{t('set.look.title')}</h4>
  <div class="pf-list">
    <label class="pfr gr">
      <span class="gr-l"><b>{t('set.look.osIcons')}</b><small>{t('set.look.sub')}</small></span>
      <span class="grow"></span>
      <input type="checkbox" checked={look.osIcons} onchange={(e) => setOsIcons(e.currentTarget.checked)} />
    </label>
    <label class="pfr gr">
      <span class="gr-l"><b>{t('set.look.tags')}</b><small>{t('set.look.tagsSub')}</small></span>
      <span class="grow"></span>
      <input type="checkbox" checked={look.tags} onchange={(e) => setTagMarks(e.currentTarget.checked)} />
    </label>
  </div>
</section>

{#if login?.supported}
  <section>
    <h4 class="gr-t">{t('set.tray.title')}</h4>
    <div class="pf-list">
      <label class="pfr gr">
        <span class="gr-l"><b>{t('set.tray.login')}</b><small>{t('set.tray.tip')}</small></span>
        <span class="grow"></span>
        <input type="checkbox" disabled={loginBusy} checked={login.enabled} onchange={(e) => void setLogin(e.currentTarget.checked)} />
      </label>
    </div>
  </section>
{/if}

<ServersBlock />
</div>

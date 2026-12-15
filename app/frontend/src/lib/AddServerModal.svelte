<script lang="ts">
  import Modal from './Modal.svelte';
  import { t } from './i18n.svelte';
  import { native, NativeError, type AppState } from './native';

  // "Add server" (the button of the Servers menu): the address and the port of the application, the fingerprint of the certificate to
  // compare, and the trust. A server that is known with another fingerprint says so (its certificate was replaced).
  let { app, address: start = '', onclose, onconnected }: { app: AppState; address?: string; onclose: () => void; onconnected: (s: AppState) => void } = $props();

  type Step = 'pick' | 'confirm';
  let step = $state<Step>('pick');
  // svelte-ignore state_referenced_locally
  let address = $state(start);
  let fingerprint = $state('');
  let changed = $state(false);
  let busy = $state(false);
  let error = $state('');

  function fail(e: unknown): void {
    const code = e instanceof NativeError ? e.code : '';
    const key = `conn.err.${code}`;
    error = t(key) === key ? t('conn.err.generic') : t(key);
  }

  async function check(): Promise<void> {
    const a = address.trim();
    if (!a || busy) return;
    busy = true;
    error = '';
    try {
      const { fingerprint: fp } = await native.probe(a);
      address = a;
      fingerprint = fp;
      const known = app.profiles.find((p) => p.address === a);
      changed = !!known && known.fingerprint !== fp;
      // a server that is already pinned with this very certificate needs no question: it is opened
      if (known && !changed) {
        onconnected(await native.use(known.id));
        return;
      }
      step = 'confirm';
    } catch (e) {
      fail(e);
    } finally {
      busy = false;
    }
  }

  async function trust(): Promise<void> {
    busy = true;
    error = '';
    try {
      onconnected(await native.connect(address, fingerprint));
    } catch (e) {
      fail(e);
    } finally {
      busy = false;
    }
  }

  // an address that was passed (the certificate of a server changed): the check starts at once
  $effect(() => {
    if (start && step === 'pick' && !busy && !error) void check();
  });
</script>

<Modal title={t('srv.add')} {onclose}>
  {#if step === 'pick'}
    <p class="muted" style="font-size:12.5px;margin:0 0 10px">{t('conn.lead')}</p>
    <form class="fl" onsubmit={(e) => { e.preventDefault(); void check(); }}>
      <span>{t('conn.address')}</span>
      <label class="field"><input bind:value={address} placeholder={t('conn.address.ph')} autocomplete="off" spellcheck="false" /></label>
      {#if error}<div class="err" role="alert">{error}</div>{/if}
      <div class="row end"><button class="btn" type="button" onclick={onclose}>{t('common.cancel')}</button><button class="btn primary" type="submit" disabled={busy || !address.trim()}>{busy ? t('conn.checking') : t('conn.check')}</button></div>
    </form>
  {:else}
    <div class="fl">
      <span>{t('conn.fp.title')}</span>
      <div class="fp">{fingerprint}</div>
      <small>{address}</small>
    </div>
    {#if changed}<div class="warnbox" role="alert">{t('conn.fp.changed')}</div>{:else}<p class="muted" style="font-size:12.5px">{t('conn.fp.hint')}</p>{/if}
    {#if error}<div class="err" role="alert">{error}</div>{/if}
    <div class="row end" style="margin-top:12px">
      <button class="btn" type="button" onclick={() => { step = 'pick'; error = ''; }}>{t('conn.back')}</button>
      <button class="btn primary" type="button" disabled={busy} onclick={trust}>{t('conn.fp.trust')}</button>
    </div>
  {/if}
</Modal>

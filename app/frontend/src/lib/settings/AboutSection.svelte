<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import { native } from '../native';
  import { showToast } from '../toast';

  // "About the application", laid out as on the phones: the logo and the version, three rows and who made it.
  const SOURCE = 'https://github.com/bolgov0zero/linager';
  /** What the application is made of, and under which licences. */
  const LICENSES: [string, string, string][] = [
    ['Linager', 'Apache 2.0', '© 2026 bolgov0zero'],
    ['Ubuntu', 'UFL 1.0', '© Canonical Ltd.'],
    ['Lucide', 'ISC', 'lucide.dev'],
    ['Svelte', 'MIT', 'svelte.dev'],
    ['xterm.js', 'MIT', 'xtermjs.org'],
    ['CodeMirror', 'MIT', 'codemirror.net'],
    ['IronRDP', 'MIT / Apache 2.0', 'Devolutions'],
    ['noble-ciphers, noble-hashes', 'MIT', 'paulmillr.com'],
    ['Wails', 'MIT', 'wails.io'],
  ];

  let version = $state('');
  let licenses = $state(false);

  onMount(() => void native.state().then((s) => (version = s.version)).catch(() => undefined));

  const open = (url: string): void => void native.webExternal(url).catch(() => showToast(t('common.genericError')));
  async function copyVersion(): Promise<void> {
    try {
      await native.clipboardWrite(version);
      showToast(t('about.copied'));
    } catch {
      showToast(t('common.genericError'));
    }
  }
</script>

<div class="set-sec about">
  <div class="ab-hero">
    <img class="ab-logo" src="icon.svg" alt="" />
    <h3>Linager</h3>
    <p>{t('about.tagline')}</p>
    {#if version}<button class="ab-ver mono" type="button" title={t('about.copyVersion')} onclick={copyVersion}>{version}<Icon name="copy" size={14} /></button>{/if}
  </div>
  <div class="ab-links">
    <button type="button" onclick={() => open(SOURCE)}><Icon name="code" size={17} /><span>{t('about.source')}</span><small>GitHub</small><Icon name="chevron-right" size={14} /></button>
    <button type="button" onclick={() => open(`${SOURCE}/releases`)}><Icon name="sparkles" size={17} /><span>{t('about.news')}</span><small>{version}</small><Icon name="chevron-right" size={14} /></button>
    <button type="button" onclick={() => (licenses = true)}><Icon name="shield-check" size={17} /><span>{t('about.licenses')}</span><small>Apache 2.0</small><Icon name="chevron-right" size={14} /></button>
  </div>
  <div class="ab-foot">
    <span>Copyright © 2026 bolgov0zero</span>
    <span>{t('about.font')}</span>
  </div>
</div>

{#if licenses}
  <Modal title={t('about.licenses')} onclose={() => (licenses = false)}>
    <ul class="ab-lic">
      {#each LICENSES as [name, license, note] (name)}
        <li><div><b>{name}</b><em>{license}</em></div><small>{note}</small></li>
      {/each}
    </ul>
  </Modal>
{/if}

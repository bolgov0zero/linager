<script lang="ts">
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import { MESSAGE_MAX, type MessageKind, type Reply } from './protocol';

  // The message to the person at the computer: the kind, the text (with ready ones), and what became of what was sent. It lies over the
  // picture, so the screen stays in view.
  let { draft = $bindable(''), kind = $bindable('info'), sent, reply, user, onsend, onagain, onclose }: {
    draft?: string;
    kind?: MessageKind;
    /** The message that was sent and when; null while it is being written. */
    sent: { kind: MessageKind; text: string; at: Date } | null;
    reply: (Reply & { at: Date }) | null;
    /** The user of the session at the computer. */
    user: string;
    onsend: () => void;
    onagain: () => void;
    onclose: () => void;
  } = $props();

  const READY = ['assist.msg.ready.restart', 'assist.msg.ready.hands', 'assist.msg.ready.done'];
  const length = $derived([...draft.trim()].length);
  const time = (d: Date): string => d.toLocaleTimeString(i18n.locale, { hour: '2-digit', minute: '2-digit' });
  const state = $derived.by((): { tone: 'info' | 'ok' | 'warn'; icon: string; name: string; sub: string } | null => {
    if (!sent) return null;
    if (!reply) return { tone: 'info', icon: 'monitor', name: t('assist.msg.sending'), sub: time(sent.at) };
    if (reply.state === 'unavailable') return { tone: 'warn', icon: 'triangle-alert', name: t('assist.msg.nobody'), sub: t('assist.msg.nobodyText') };
    if (reply.state === 'shown') return { tone: 'info', icon: 'monitor', name: t('assist.msg.shown'), sub: `${time(reply.at)} · ${t(sent.kind === 'ask' ? 'assist.msg.waitAnswer' : 'assist.msg.waitOk')}` };
    const name = reply.answer === 'ok' ? t('assist.msg.read') : t('assist.msg.answer', { answer: t(reply.answer === 'yes' ? 'assist.msg.yes' : 'assist.msg.no') });
    return { tone: reply.answer === 'no' ? 'warn' : 'ok', icon: reply.answer === 'no' ? 'x' : 'check', name, sub: user ? `${time(reply.at)} · ${user}` : time(reply.at) };
  });
</script>

<div class="amsg" role="dialog" aria-label={t('assist.msg.title')}>
  <h4>{t('assist.msg.title')}<button class="btn xs" type="button" aria-label={t('common.close')} onclick={onclose}><Icon name="x" size={14} /></button></h4>
  {#if !sent}
    <span class="seg sm" role="group" aria-label={t('assist.msg.title')}>
      <button type="button" aria-pressed={kind === 'info'} onclick={() => (kind = 'info')}>{t('assist.msg.info')}</button>
      <button type="button" aria-pressed={kind === 'ask'} onclick={() => (kind = 'ask')}>{t('assist.msg.ask')}</button>
    </span>
    <textarea bind:value={draft} maxlength={MESSAGE_MAX} placeholder={t('assist.msg.placeholder')} aria-label={t('assist.msg.placeholder')}></textarea>
    <div class="amsg-ready">{#each READY as k (k)}<button type="button" class="chip" onclick={() => (draft = t(k))}>{t(k)}</button>{/each}</div>
    <div class="amsg-foot">
      <span class="dim mono">{length}/{MESSAGE_MAX}</span><span class="grow"></span>
      <span class="dim">{t(kind === 'ask' ? 'assist.msg.buttonsAsk' : 'assist.msg.buttonsInfo')}</span>
      <button class="btn primary sm" type="button" disabled={length === 0} onclick={onsend}>{t('assist.msg.send')}</button>
    </div>
  {:else}
    <div class="amsg-q">{sent.text}</div>
    {#if state}<div class="amsg-st {state.tone}" role="status"><Icon name={state.icon} size={16} /><div><b>{state.name}</b><small>{state.sub}</small></div></div>{/if}
    <div class="amsg-foot"><span class="grow"></span><button class="btn sm" type="button" onclick={onagain}>{t('assist.msg.again')}</button></div>
  {/if}
</div>

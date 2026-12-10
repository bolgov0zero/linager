<script lang="ts" module>
  // The open dialogs, the topmost last: Escape closes only that one (a dialog opened from a dialog leaves its parent open).
  const stack: symbol[] = [];
</script>

<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';

  // A dialog over the page for a form: the title, the body and a row of buttons. It closes with the cross and Escape;
  // a click outside does not close it (a typed text must not be lost by a slip).
  let { title, onclose, wide = false, cls = '', children, foot, extra, head }: { title: string; onclose: () => void; wide?: boolean; /** A class of the dialog, for a window of its own shape. */ cls?: string; children: Snippet; foot?: Snippet; /** A button beside the cross. */ extra?: Snippet; /** Instead of the plain title. */ head?: Snippet } = $props();

  const me = Symbol();
  $effect(() => {
    stack.push(me);
    return () => void stack.splice(stack.indexOf(me), 1);
  });
  // a question that lies over the dialog takes Escape first (Confirm marks the event)
  const escape = (e: KeyboardEvent): void => {
    if (e.key === 'Escape' && !e.defaultPrevented && stack[stack.length - 1] === me) onclose();
  };
</script>

<svelte:window onkeydown={escape} />

<div class="dlg-scrim" role="presentation">
  <div class="dlg mdl {cls}" class:wide role="dialog" aria-modal="true" aria-label={title}>
    {#snippet cross()}<button class="btn xs" type="button" aria-label={t('common.close')} onclick={onclose}><Icon name="x" size={14} /></button>{/snippet}
    <div class="mdl-h">{#if head}{@render head()}{:else}<h3>{title}</h3>{/if}{#if extra}<span class="mdl-act">{@render extra()}{@render cross()}</span>{:else}{@render cross()}{/if}</div>
    <div class="mdl-b">{@render children()}</div>
    {#if foot}<div class="mdl-f">{@render foot()}</div>{/if}
  </div>
</div>

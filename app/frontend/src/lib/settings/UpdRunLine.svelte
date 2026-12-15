<script lang="ts">
  // The line under the head of an update block (server, application): a bar, a word on the left, what is known on the right. The bar is
  // filled when the percent is known (a download) and runs to and fro when it is not; it is amber while the other side is away (a restart).
  let { label, pct = null, warn = false, tail = '', since = 0 }: {
    label: string;
    /** 0..100, or null when nothing says how far it is. */
    pct?: number | null;
    warn?: boolean;
    /** Something to say after the percent (a size). */
    tail?: string;
    /** When it began (ms): the time that has passed is shown at the right. 0: no time. */
    since?: number;
  } = $props();

  let now = $state(Date.now());
  $effect(() => {
    if (!since) return;
    now = Date.now();
    const timer = setInterval(() => (now = Date.now()), 1000);
    return () => clearInterval(timer);
  });
  const sec = $derived(since ? Math.max(0, Math.floor((now - since) / 1000)) : -1);
  const clock = $derived(sec < 0 ? '' : `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, '0')}`);
  const right = $derived([pct === null ? '' : `${Math.round(pct)}%`, tail, clock].filter(Boolean).join(' · '));
</script>

<div class="pfr gr line" role="progressbar" aria-label={label} aria-valuemin="0" aria-valuemax="100" aria-valuenow={pct === null ? undefined : Math.round(pct)}>
  <div class="run-line" class:warn>
    <span class="bar" class:busy={pct === null}><i style={pct === null ? undefined : `width:${pct}%`}></i></span>
    <span class="tx"><span>{label}</span><span class="tm">{right}</span></span>
  </div>
</div>

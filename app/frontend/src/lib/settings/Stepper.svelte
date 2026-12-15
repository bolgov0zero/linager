<script lang="ts">
  import Icon from '../Icon.svelte';

  // A number with a minus and a plus: for a small whole number with a known range (a limit, a number of days, a percent).
  let { value, min = 1, max, step = 1, unit = '', label, disabled = false, onchange }: {
    value: number;
    min?: number;
    max: number;
    step?: number;
    /** A short word after the number (days, percent). */
    unit?: string;
    label: string;
    disabled?: boolean;
    onchange: (v: number) => void;
  } = $props();
</script>

<span class="step" role="group" aria-label={label}>
  <button type="button" aria-label="−" disabled={disabled || value <= min} onclick={() => onchange(Math.max(min, value - step))}><Icon name="minus" size={14} /></button>
  <b>{value}</b>{#if unit}<u>{unit}</u>{/if}
  <button type="button" aria-label="+" disabled={disabled || value >= max} onclick={() => onchange(Math.min(max, value + step))}><Icon name="plus" size={14} /></button>
</span>

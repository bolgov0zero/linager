<script lang="ts">
  // A switch whose position is the state of the server: a click only asks (onflip), the knob moves when `checked` changes,
  // so a change that needs a confirmation or fails never shows a state that is not there.
  // The position the click gave is put back by hand before asking. (A cancelled click is not used: the browser restores the old
  // position after the new state has been drawn, and a switch changed at once stayed where it was.)
  let { checked, label, disabled = false, onflip }: { checked: boolean; label: string; disabled?: boolean; onflip: () => void } = $props();
</script>

<label class="sw"><input type="checkbox" role="switch" aria-label={label} {checked} {disabled} onchange={(e) => { e.currentTarget.checked = checked; onflip(); }} /><i></i></label>

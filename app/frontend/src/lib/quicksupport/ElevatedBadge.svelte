<script lang="ts">
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';

  // The shield of a computer whose Quick Support program has the rights of an administrator. Without them there is no badge.
</script>

<span class="elev" role="img" aria-label={t('qs.elevated')} title={t('qs.elevated')}><Icon name="shield" size={11} /></span>

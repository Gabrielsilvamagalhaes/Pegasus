<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ServiceState } from '../../types/systemd/systemd'

/** The state of a service, by its shape and its color. */
defineProps<{ state: ServiceState }>()
const { t } = useI18n()
</script>

<template>
  <span class="dot" :class="state" role="img" :aria-label="t(`systemd.state.${state}`)" />
</template>

<style scoped src="../docker/containerDot.css"></style>
<style scoped>
.failed,
.retrying {
  background: var(--danger);
}

.done {
  border-color: var(--success);
}
</style>

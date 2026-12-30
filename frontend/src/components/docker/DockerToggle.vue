<script setup lang="ts">
import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { dockerServiceKey } from '../../services/docker/dockerService'
import { useDockerPanelStore } from '../../stores/docker/useDockerPanelStore'
import SystemLogo from '../icons/SystemLogo.vue'

const { t } = useI18n()
const panel = useDockerPanelStore()
// Optional: a window built without the service has nothing to open.
const service = inject(dockerServiceKey, null)
</script>

<template>
  <button
    v-if="service"
    type="button"
    class="quiet"
    name="toggle-docker"
    data-glass="cap"
    :aria-expanded="panel.isOpen"
    :aria-label="t('docker.title')"
    :title="t('docker.title')"
    @click="panel.toggle()"
  >
    <SystemLogo name="docker" :size="17" />
    <span>{{ t('docker.title') }}</span>
  </button>
</template>

<style scoped>
button {
  min-height: 28px;
  padding: 0 10px;
}

button[aria-expanded="true"] {
  background: var(--surface-selected);
}

/* Under this width the header has no room for the word beside the search. */
@media (max-width: 1000px) {
  button {
    width: 32px;
    padding: 0;
  }

  span {
    display: none;
  }
}
</style>

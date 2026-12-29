<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ContainerActionFailure } from '../../composables/docker/useContainerActions'
import { useFailureText } from '../../composables/useFailureText'
import WindowIcon from '../icons/WindowIcon.vue'

/** What Docker did not do, in its own words. */
const props = defineProps<{ failed: ContainerActionFailure }>()
const emit = defineEmits<{ dismiss: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const name = computed(() => props.failed.name || t('docker.containers.alone'))
</script>

<template>
  <div class="failed" role="alert">
    <span>
      <strong>{{ t(`docker.failed.${failed.asked}`, { name }) }}</strong>
      {{ textOf(failed.failure) }}
    </span>
    <button
      type="button"
      class="icon"
      name="dismiss-docker-failure"
      :aria-label="t('docker.dismiss')"
      :title="t('docker.dismiss')"
      @click="emit('dismiss')"
    >
      <WindowIcon name="close" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.failed {
  display: flex;
  gap: 8px;
  align-items: start;
  padding: 10px 6px 10px 12px;
  border-radius: 8px;
  background: var(--surface-failure);
}

span {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

strong {
  color: var(--danger);
  font-weight: 600;
}

button {
  width: 24px;
  min-height: 24px;
}
</style>

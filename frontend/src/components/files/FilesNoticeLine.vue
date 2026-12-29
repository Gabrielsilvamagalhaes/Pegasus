<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { FilesNotice } from '../../composables/files/useEntryActions'
import WindowIcon from '../icons/WindowIcon.vue'

/** What the last action had to say, until it is dismissed or another speaks. */
defineProps<{ notice: FilesNotice }>()
const emit = defineEmits<{ dismiss: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="notice" role="status">
    <p :class="{ failure: notice.isFailure }">{{ notice.text }}</p>
    <button
      type="button"
      class="icon"
      name="dismiss-files-notice"
      :aria-label="t('files.panel.dismiss')"
      :title="t('files.panel.dismiss')"
      @click="emit('dismiss')"
    >
      <WindowIcon name="close" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.notice {
  display: flex;
  flex: none;
  gap: 6px;
  align-items: start;
  margin: 6px 0 0 4px;
  padding: 6px 4px 6px 10px;
  border-radius: var(--radius);
  background: var(--surface);
}

p {
  flex: 1;
  min-width: 0;
  max-height: 9em;
  overflow-y: auto;
  font-size: 12px;
}

.icon {
  width: 24px;
  min-height: 24px;
}
</style>

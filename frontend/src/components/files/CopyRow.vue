<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import { longSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import type { FileCopy } from '../../types/files/files'
import WindowIcon from '../icons/WindowIcon.vue'

/** One upload or download: how far it is, or how it ended. */
const props = defineProps<{ copy: FileCopy }>()
const emit = defineEmits<{ cancel: []; dismiss: [] }>()

const { t } = useI18n()
const textOf = useFilesFailureText()
const name = computed(() => shownText(props.copy.name))
const isRunning = computed(() => props.copy.state === 'running')

const titleKeys = {
  upload: { running: 'upload', done: 'uploaded', failed: 'uploadFailed', cancelled: 'uploadCancelled' },
  download: {
    running: 'download',
    done: 'downloaded',
    failed: 'downloadFailed',
    cancelled: 'downloadCancelled',
  },
} as const
const title = computed(() => {
  const { direction, state, total } = props.copy
  return t(`files.copy.${titleKeys[direction][state]}`, { name: name.value, count: total }, total)
})
const progress = computed(() => {
  const { bytes, size, done, total } = props.copy
  const ofBytes = t('files.copy.ofBytes', { done: longSize(bytes), size: longSize(size) })
  if (total < 2) return ofBytes
  return `${t('files.copy.ofFiles', { number: Math.min(done + 1, total), total })}, ${ofBytes}`
})
</script>

<template>
  <div class="copy">
    <p class="title" :title="title">{{ title }}</p>
    <button
      type="button"
      class="icon"
      :name="isRunning ? 'cancel-copy' : 'dismiss-copy'"
      :aria-label="t(isRunning ? 'files.copy.cancel' : 'files.copy.dismiss', { name })"
      :title="t(isRunning ? 'files.copy.cancel' : 'files.copy.dismiss', { name })"
      @click="isRunning ? emit('cancel') : emit('dismiss')"
    >
      <WindowIcon name="close" :size="14" />
    </button>
    <template v-if="isRunning">
      <progress :max="copy.size || 1" :value="copy.bytes" :aria-label="title" />
      <p class="detail">{{ progress }}</p>
    </template>
    <p v-if="copy.failure" class="detail failure" role="alert">{{ textOf(copy.failure) }}</p>
  </div>
</template>

<style scoped>
.copy {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 2px 6px;
  align-items: center;
  padding: 4px 4px 8px 10px;
  border-radius: var(--radius);
  background: var(--surface);
}

.title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

progress,
.detail {
  grid-column: 1 / -1;
}

progress {
  width: calc(100% - 6px);
  height: 4px;
  overflow: hidden;
  border: 0;
  border-radius: 2px;
  background: var(--surface-selected);
  appearance: none;
}

progress::-webkit-progress-bar {
  background: transparent;
}

progress::-webkit-progress-value {
  background: var(--you);
}

.detail {
  color: var(--text-muted);
  font-size: 12px;
}

.detail.failure {
  color: var(--danger);
}

.icon {
  width: 24px;
  min-height: 24px;
}
</style>

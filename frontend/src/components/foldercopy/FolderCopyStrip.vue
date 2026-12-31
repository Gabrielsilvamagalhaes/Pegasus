<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFolderCopyWords } from '../../composables/foldercopy/useFolderCopyWords'
import type { FolderCopy } from '../../types/foldercopy/folderCopy'

/** How the copy of a folder goes, with the way to stop it. */
const props = defineProps<{ copy: FolderCopy }>()
const emit = defineEmits<{ stop: []; close: []; changes: [] }>()

const { t } = useI18n()
const { title, detail } = useFolderCopyWords(() => props.copy)
const isCopying = computed(() => props.copy.state === 'copying')
const isBroken = computed(() => !isCopying.value && props.copy.state !== 'copied')
/** What a download changed is on this computer, and not in Agent changes. */
const hasChanges = computed(
  () => !isCopying.value && props.copy.direction === 'upload' && props.copy.doneFiles > 0,
)
const share = computed(() => {
  const { bytes, doneBytes, files, doneFiles } = props.copy
  return bytes > 0 ? Math.min(doneBytes / bytes, 1) : doneFiles / Math.max(files, 1)
})
</script>

<template>
  <section class="copy" :class="{ broken: isBroken }" :data-copy="copy.state">
    <div class="words">
      <!-- Told aloud when it starts and ends, and not at every file. -->
      <h2 :role="isCopying ? undefined : 'status'">{{ title }}</h2>
      <p>{{ detail }}</p>
    </div>
    <button v-if="isCopying" type="button" name="stop-copy" @click="emit('stop')">
      {{ t('foldercopy.stop') }}
    </button>
    <div v-else class="actions">
      <button v-if="hasChanges" type="button" name="see-changes" @click="emit('changes')">
        {{ t('foldercopy.changes') }}
      </button>
      <button type="button" name="close-copy" @click="emit('close')">
        {{ t('foldercopy.close') }}
      </button>
    </div>
    <progress v-if="isCopying" :value="share" max="1" :aria-label="t('foldercopy.progress')" />
  </section>
</template>

<style scoped>
.copy {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px 16px;
  align-items: center;
  padding: 12px 18px 14px;
  border-top: 3px solid var(--you);
  background: var(--surface-raised);
}

.broken {
  border-top-color: var(--danger);
}

h2 {
  font-size: 14px;
  overflow-wrap: anywhere;
}

p {
  color: var(--text-muted);
  font-size: 13px;
  overflow-wrap: anywhere;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
}

progress {
  grid-column: 1 / -1;
  width: 100%;
  height: 6px;
  overflow: hidden;
  appearance: none;
  border: 0;
  border-radius: 3px;
  background: var(--surface);
}

progress::-webkit-progress-bar {
  background: var(--surface);
}

progress::-webkit-progress-value {
  border-radius: 3px;
  background: var(--you);
}

@media (max-width: 760px) {
  .copy {
    padding: 10px 14px 12px;
  }

  .copy:not([data-copy="copying"]) {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

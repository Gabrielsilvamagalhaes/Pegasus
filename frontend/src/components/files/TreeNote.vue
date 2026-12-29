<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import type { NoteRow } from '../../types/files/folderTree'

/** What there is to say about a folder, in a line under it. */
const props = defineProps<{ row: NoteRow }>()

const { t } = useI18n()
const textOf = useFilesFailureText()
const text = computed(() => {
  const { note, folder } = props.row
  if (note === 'failed') return folder.failure ? textOf(folder.failure) : ''
  const count = note === 'cut' ? folder.entries.length : folder.unlisted
  return t(`files.tree.note.${note}`, { count }, count)
})
</script>

<template>
  <!-- biome-ignore lint/a11y/useFocusableInteractive: there is nothing to do with it -->
  <div
    class="note"
    :class="{ failure: row.note === 'failed' }"
    role="treeitem"
    aria-disabled="true"
    :aria-level="row.level"
    :title="text"
    :style="{ '--level': row.level - 1 }"
  >
    {{ text }}
  </div>
</template>

<style scoped>
.note {
  height: 26px;
  padding: 0 8px 0 calc(26px + 16px * var(--level));
  overflow: hidden;
  color: var(--text-muted);
  font-size: 12px;
  line-height: 26px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.failure {
  color: var(--danger);
}
</style>

<script setup lang="ts">
import { useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSeenToEnd } from '../../composables/approval/useSeenToEnd'
import type { FileComparison } from '../../types/linediff/lineDiff'
import ChangeCount from '../linediff/ChangeCount.vue'
import FileComparisonBody from '../linediff/FileComparisonBody.vue'

/** What a request does to a file, in a box that scrolls and gives way to the buttons. */
const props = defineProps<{ comparison: FileComparison; shown: boolean }>()
/** Whether the end of it was in view. */
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'), () => props.shown)
watch(seen, (isRead) => emit('read', isRead))
</script>

<template>
  <div class="heading">
    <p>{{ t('approval.changes.title') }}</p>
    <ChangeCount
      v-if="comparison.outcome === 'lines'"
      :added="comparison.diff.added"
      :removed="comparison.diff.removed"
    />
  </div>
  <!-- biome-ignore lint/a11y/noNoninteractiveTabindex: without it the keyboard cannot scroll the lines -->
  <div ref="box" class="box" tabindex="0">
    <FileComparisonBody :comparison="comparison" />
  </div>
</template>

<style scoped>
.heading {
  display: flex;
  flex: none;
  gap: 10px;
  align-items: center;
}

/* Not less than four lines: the prompt scrolls before that. */
.box {
  flex: 0 1 auto;
  min-height: 84px;
  max-height: 280px;
  overflow-y: auto;
  border: 1px solid var(--agent);
  border-radius: 10px;
  background: var(--surface);
}
</style>

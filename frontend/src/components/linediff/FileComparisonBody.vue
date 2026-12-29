<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import type { FileComparison } from '../../types/linediff/lineDiff'
import LineDiffTable from './LineDiffTable.vue'

/** What changed in a file, or why that cannot be told by lines. */
const props = defineProps<{ comparison: FileComparison }>()

const { t } = useI18n()
const explanation = computed(() => {
  const { outcome, beforeSize, afterSize } = props.comparison
  if (outcome === 'lines') return ''
  const sizes = { before: longSize(beforeSize), after: longSize(afterSize) }
  if (beforeSize < 0) return t(`linediff.${outcome}.created`, sizes)
  if (afterSize < 0) return t(`linediff.${outcome}.removed`, sizes)
  return t(`linediff.${outcome}.changed`, sizes)
})
</script>

<template>
  <p v-if="explanation" class="explanation">{{ explanation }}</p>
  <LineDiffTable v-else :diff="comparison.diff" />
</template>

<style scoped>
.explanation {
  padding: 12px 14px;
  color: var(--text-muted);
}
</style>

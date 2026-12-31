<script setup lang="ts">
import {
  type DifferenceSource,
  useChangeDifference,
} from '../../composables/agentchanges/useChangeDifference'
import { useFailureText } from '../../composables/useFailureText'
import FileComparisonBody from './FileComparisonBody.vue'

/** What changed in the file that `source` knows by `id`, read when this appears. */
const props = defineProps<{ source: DifferenceSource; id: number; loading: string }>()

const textOf = useFailureText()
const { comparison, failure } = useChangeDifference(props.source, () => props.id)
</script>

<template>
  <FileComparisonBody v-if="comparison" :comparison="comparison" />
  <p v-else-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
  <p v-else class="loading">{{ loading }}</p>
</template>

<style scoped>
.loading,
.failure {
  padding: 12px 16px;
}

.loading {
  color: var(--text-muted);
}
</style>

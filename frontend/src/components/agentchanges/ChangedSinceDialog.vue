<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { fileNameOf } from '../../composables/agentchanges/changeWords'
import type { ChangeTurn } from '../../composables/agentchanges/useChangeTurn'
import { useMomentText } from '../../composables/agentchanges/useMomentText'
import FileComparisonBody from '../linediff/FileComparisonBody.vue'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks before an undo loses what somebody changed after the agent. */
const props = defineProps<{ turning: ChangeTurn }>()

const { t } = useI18n()
const momentOf = useMomentText()
const { question, isBusy } = props.turning

const isOpen = computed({
  get: () => question.value !== null,
  set: (open) => {
    if (!open && question.value) props.turning.dismiss()
  },
})
const shown = computed(() => {
  if (!question.value) return null
  const { change, direction, found } = question.value
  const removes = direction === 'undo' && change.created
  const effect = removes ? 'remove' : 'replace'
  return {
    direction,
    effect: found.exists ? effect : 'create',
    title: `agentchanges.question.title.${found.exists ? 'exists' : 'gone'}`,
    words: {
      name: fileNameOf(change.path),
      host: change.hostName,
      moment: momentOf(found.modifiedAt),
    },
    comparison: found.effect,
  }
})
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="shown ? t(shown.title, shown.words) : ''">
    <template v-if="shown">
      <p>{{ t(`agentchanges.question.${shown.direction}.${shown.effect}`, shown.words) }}</p>
      <!-- biome-ignore lint/a11y/noNoninteractiveTabindex: without it the keyboard cannot scroll the lines -->
      <div class="effect" tabindex="0">
        <FileComparisonBody :comparison="shown.comparison" />
      </div>
      <div class="actions">
        <button type="button" name="keep-file" @click="isOpen = false">
          {{ t('agentchanges.question.cancel') }}
        </button>
        <button
          type="button"
          :class="{ danger: shown.effect !== 'create' }"
          name="turn-anyway"
          :disabled="isBusy"
          @click="turning.confirm()"
        >
          {{ t(`agentchanges.question.confirm.${shown.direction}.${shown.effect}`) }}
        </button>
      </div>
    </template>
  </WindowDialog>
</template>

<style scoped>
.effect {
  max-height: min(320px, 45vh);
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>

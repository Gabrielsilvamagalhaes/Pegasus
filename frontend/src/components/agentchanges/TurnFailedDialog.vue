<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { fileNameOf } from '../../composables/agentchanges/changeWords'
import type { ChangeTurn } from '../../composables/agentchanges/useChangeTurn'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import type { AgentChange } from '../../types/agentchanges/agentChange'
import WindowDialog from '../window/WindowDialog.vue'

/** Tells why an undo failed, and whether the file is still as it was. */
const props = defineProps<{ turning: ChangeTurn }>()
const emit = defineEmits<{ connect: [change: AgentChange] }>()

/** After these the server may have done it all the same. */
const unknownOutcomes = [
  'files.connection_lost',
  'files.no_answer',
  'files.uncertain',
  'files.half_written',
]

const { t } = useI18n()
const textOf = useFilesFailureText()
const { failed } = props.turning

const isOpen = computed({
  get: () => failed.value !== null,
  set: (open) => {
    if (!open && failed.value) props.turning.dismiss()
  },
})
const isUnknown = computed(
  () => !!failed.value && unknownOutcomes.includes(failed.value.failure.code),
)
const words = computed(() => ({
  name: fileNameOf(failed.value?.change.path ?? ''),
  host: failed.value?.change.hostName ?? '',
  action: t(`agentchanges.${failed.value?.direction ?? 'undo'}`),
}))

function onConnectClick(): void {
  const change = failed.value?.change
  isOpen.value = false
  if (change) emit('connect', change)
}
</script>

<template>
  <WindowDialog
    v-model:open="isOpen"
    :title="t(`agentchanges.failed.title.${isUnknown ? 'unknown' : 'unchanged'}`, words)"
  >
    <template v-if="failed">
      <p role="alert">{{ textOf(failed.failure) }}</p>
      <p v-if="isUnknown">{{ t('agentchanges.failed.again', words) }}</p>
      <div class="actions">
        <button type="button" name="close-failure" @click="isOpen = false">
          {{ t('agentchanges.failed.close') }}
        </button>
        <button v-if="isUnknown" type="button" name="connect-again" @click="onConnectClick">
          {{ t('agentchanges.failed.connect') }}
        </button>
      </div>
    </template>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>

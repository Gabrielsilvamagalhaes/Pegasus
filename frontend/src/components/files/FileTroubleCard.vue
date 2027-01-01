<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import { useTroubleText } from '../../composables/files/useTroubleText'
import type { CallFailure } from '../../services/callFailure'
import { type FileTroubleAction, mainActions, troubleActions } from '../../services/files/fileTrouble'
import type { OpenFile } from '../../types/files/openFile'

/** Says why a file was not opened or saved, and what the user can do. */
const props = defineProps<{ file: OpenFile; user: string; actionFailure: CallFailure | null }>()
const emit = defineEmits<{ act: [action: FileTroubleAction] }>()

const { t } = useI18n()
const textOf = useFilesFailureText()
const trouble = useTroubleText(
  () => props.file,
  () => props.user,
)
const actions = computed(() => {
  if (!trouble.value) return []
  const { kind, line } = trouble.value
  return troubleActions[kind].filter((action) => action !== 'goToLine' || line)
})
const looksOf = (action: FileTroubleAction) => ({
  danger: action === 'mine',
  primary: mainActions.includes(action),
})
</script>

<template>
  <div v-if="trouble" class="trouble" role="alert">
    <h2>{{ trouble.title }}</h2>
    <p>{{ trouble.text }}</p>
    <pre v-if="trouble.output">{{ trouble.output }}</pre>
    <div v-if="actions.length" class="actions">
      <button
        v-for="action in actions"
        :key="action"
        type="button"
        :class="looksOf(action)"
        :name="`trouble-${action}`"
        :disabled="file.isBusy"
        @click="emit('act', action)"
      >
        {{ t(`files.trouble.${action}`, { line: trouble.line }) }}
      </button>
    </div>
    <p v-if="actionFailure" class="failure">{{ textOf(actionFailure) }}</p>
  </div>
</template>

<style scoped>
.trouble {
  display: grid;
  flex: 0 1 auto;
  gap: 10px;
  min-height: 0;
  margin: 2px 14px 8px;
  padding: 14px 16px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
}

p:not(.failure) {
  color: var(--text-muted);
}

pre {
  margin: 0;
  padding: 8px 10px;
  overflow-x: auto;
  border-radius: 6px;
  background: color-mix(in srgb, var(--text) 8%, transparent);
  font: 12px / 1.5 var(--font-terminal);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>

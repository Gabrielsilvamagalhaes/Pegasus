<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useStrayInputGuard } from '../../composables/hostkey/useStrayInputGuard'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { HostKeyQuestion } from '../../types/hostkey/hostKey'
import { endpointText } from './endpointText'

const props = defineProps<{
  question: HostKeyQuestion
  answering: boolean
  failure: CallFailure | null
}>()
const emit = defineEmits<{ answer: [trusted: boolean] }>()

const { t } = useI18n()
const textOf = useFailureText()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const ready = useStrayInputGuard()

const blocked = computed(() => !ready.value || props.answering)
const endpoint = computed(() => endpointText(props.question))
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))

// Modal, so it covers the window and takes the keyboard from the terminal.
// Closing gives the focus back.
onMounted(() => dialog.value?.showModal())
onBeforeUnmount(() => dialog.value?.close())

function onEscape(): void {
  if (!blocked.value) emit('answer', false)
}
</script>

<template>
  <dialog
    ref="dialog"
    role="alertdialog"
    aria-labelledby="host-key-title"
    aria-describedby="host-key-explanation"
    @cancel.prevent="onEscape"
  >
    <h1 id="host-key-title">{{ t('hostkey.question.title') }}</h1>
    <p id="host-key-explanation">{{ t('hostkey.question.explanation', { endpoint }) }}</p>
    <dl>
      <dt>{{ t('hostkey.question.endpoint') }}</dt>
      <dd>{{ endpoint }}</dd>
      <dt>{{ t('hostkey.question.algorithm') }}</dt>
      <dd>{{ question.algorithm }}</dd>
      <dt>{{ t('hostkey.question.fingerprint') }}</dt>
      <dd>{{ question.fingerprint }}</dd>
    </dl>
    <p>{{ t('hostkey.question.consequence') }}</p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <div class="actions">
      <button type="button" name="refuse-key" :disabled="blocked" @click="emit('answer', false)">
        {{ t('hostkey.question.refuse') }}
      </button>
      <button type="button" name="trust-key" :disabled="blocked" @click="emit('answer', true)">
        {{ t('hostkey.question.trust') }}
      </button>
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(560px, 100% - 32px);
  padding: 20px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-raised);
  color: var(--text);
}

dialog::backdrop {
  background: rgb(0 0 0 / 60%);
}

h1 {
  margin: 0;
  font-size: 20px;
}

dl {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 6px 14px;
}

dt {
  color: var(--text-muted);
}

dd {
  margin: 0;
  font-family: var(--font-terminal);
  overflow-wrap: anywhere;
  user-select: text;
}

.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

button {
  padding: 8px 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

button:disabled {
  opacity: 0.6;
}
</style>

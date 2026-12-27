<script setup lang="ts">
import { computed, onMounted, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCredentialAnswer } from '../../composables/credentials/useCredentialAnswer'
import { useSecretEntry } from '../../composables/credentials/useSecretEntry'
import { useFailureText } from '../../composables/useFailureText'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import type { OpenCredentialQuestion } from '../../types/credentials/credential'

const props = defineProps<{ question: OpenCredentialQuestion }>()

const { t } = useI18n()
const textOf = useFailureText()
const { answering, failure, answer, dismiss } = useCredentialAnswer(
  injectRequired(credentialServiceKey),
  props.question,
)
// Read from the elements on submit so the secret never becomes reactive state.
const secretInput = useTemplateRef<HTMLInputElement>('secretInput')
const promptForm = useTemplateRef<HTMLFormElement>('promptForm')
const saveInput = useTemplateRef<HTMLInputElement>('saveInput')

const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const saveText = computed(() =>
  t(props.question.saved ? 'credentials.prompt.replace' : 'credentials.prompt.save'),
)

const { hold, release } = useSecretEntry(promptForm, () => ({
  id: props.question.questionId,
  name: props.question.label,
}))
watch(failure, (failed) => failed && hold())

onMounted(() => {
  if (props.question.takesFocus) secretInput.value?.focus()
})

function onCredentialSubmit(): void {
  const input = secretInput.value
  if (!input || answering.value) return
  void answer(input.value, saveInput.value?.checked ?? false)
  input.value = ''
}

function onDismissClick(): void {
  release()
  void dismiss()
}
</script>

<template>
  <form ref="promptForm" role="dialog" aria-labelledby="credential-title" @submit.prevent="onCredentialSubmit">
    <h1 id="credential-title">{{ t('credentials.prompt.title', { name: question.label }) }}</h1>
    <p>{{ t('credentials.prompt.target', { ...question }) }}</p>
    <p v-if="question.previous" class="other-host">
      {{ t('credentials.prompt.otherHost', { previous: question.previous }) }}
    </p>
    <p v-if="question.opener === 'agent'">{{ t('credentials.prompt.agent') }}</p>
    <p role="status">{{ t(`credentials.kind.${question.kind}.${question.reason}`) }}</p>
    <label class="secret">
      {{ t(`credentials.kind.${question.kind}.label`) }}
      <input ref="secretInput" name="credential" type="password" autocomplete="off" />
    </label>
    <label>
      <input ref="saveInput" name="save-credential" type="checkbox" />
      {{ saveText }}
    </label>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <div class="actions">
      <button type="submit" :disabled="answering">{{ t('credentials.prompt.submit') }}</button>
      <button type="button" name="dismiss-credential" :disabled="answering" @click="onDismissClick">
        {{ t('credentials.prompt.cancel') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
form {
  display: grid;
  gap: 14px;
  width: min(420px, 100% - 32px);
  margin: 0 auto;
  padding-top: 12vh;
}

h1,
p {
  margin: 0;
  overflow-wrap: anywhere;
}

h1 {
  font-size: 20px;
}

.secret {
  display: grid;
  gap: 4px;
  color: var(--text-muted);
}

input[type='password'] {
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
}

.other-host {
  font-weight: 600;
}

.failure {
  color: var(--danger);
}

.actions {
  display: flex;
  gap: 10px;
}

button {
  padding: 8px 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

button[type='submit'] {
  border-color: var(--accent);
  background: var(--accent);
  color: var(--accent-text);
  font-weight: 600;
}

button:disabled {
  opacity: 0.6;
}
</style>

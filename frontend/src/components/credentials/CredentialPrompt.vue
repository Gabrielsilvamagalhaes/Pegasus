<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCredentialAnswer } from '../../composables/credentials/useCredentialAnswer'
import { useFailureText } from '../../composables/useFailureText'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import type { OpenCredentialQuestion } from '../../types/credentials/credential'
import SecretPrompt from '../secretentry/SecretPrompt.vue'

const props = defineProps<{
  question: OpenCredentialQuestion
  takesFocus: (question: OpenCredentialQuestion) => boolean
}>()

const { t } = useI18n()
const textOf = useFailureText()
const { answering, failure, answer, dismiss } = useCredentialAnswer(
  injectRequired(credentialServiceKey),
  props.question,
)
const saveInput = useTemplateRef<HTMLInputElement>('saveInput')

const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const saveText = computed(() =>
  t(props.question.saved ? 'credentials.prompt.replace' : 'credentials.prompt.save'),
)
</script>

<template>
  <SecretPrompt
    aria-labelledby="credential-title"
    :entry="{ id: question.questionId, name: question.label }"
    :label="t(`credentials.kind.${question.kind}.label`)"
    :submit-text="t('credentials.prompt.submit')"
    :cancel-text="t('credentials.prompt.cancel')"
    :answering="answering"
    :answer="(secret) => answer(secret, saveInput?.checked ?? false)"
    :dismiss="dismiss"
    :takes-focus="() => takesFocus(question)"
  >
    <h1 id="credential-title">{{ t('credentials.prompt.title', { name: question.label }) }}</h1>
    <p>{{ t('credentials.prompt.target', { ...question }) }}</p>
    <p v-if="question.previous" class="other-host">
      {{ t('credentials.prompt.otherHost', { previous: question.previous }) }}
    </p>
    <p v-if="question.opener === 'agent'">{{ t('credentials.prompt.agent') }}</p>
    <p role="status">{{ t(`credentials.kind.${question.kind}.${question.reason}`) }}</p>
    <template #options>
      <label>
        <input ref="saveInput" name="save-credential" type="checkbox" />
        {{ saveText }}
      </label>
      <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    </template>
  </SecretPrompt>
</template>

<style scoped>
h1,
p {
  margin: 0;
  overflow-wrap: anywhere;
}

h1 {
  font-size: 20px;
}

.other-host {
  font-weight: 600;
}

.failure {
  color: var(--danger);
}
</style>

<script setup lang="ts">
import { computed, reactive, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import { initialTerminalSize } from '../../types/terminal/initialSize'
import type { PasswordLogin, TerminalTarget } from '../../types/terminal/terminal'

const props = defineProps<{ connecting: boolean; failure: CallFailure | null }>()
const emit = defineEmits<{ connect: [login: PasswordLogin] }>()

const { t } = useI18n()
const textOf = useFailureText()
const target = reactive<TerminalTarget>({ address: '', port: 22, user: '' })
// Read from the element on submit so the password never becomes reactive state.
const passwordInput = useTemplateRef<HTMLInputElement>('passwordInput')

const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
const submitText = computed(() =>
  t(props.connecting ? 'terminal.form.connecting' : 'terminal.form.submit'),
)

let hasSubmitted = false
const isPasswordMissing = ref(false)
function onConnectSubmit(): void {
  const input = passwordInput.value
  if (!input) return
  // A held Enter repeats the submission with the field already emptied (issue #5).
  const isEmptied = hasSubmitted && !input.value
  isPasswordMissing.value = isEmptied && !props.connecting
  if (isEmptied) return
  hasSubmitted = true
  emit('connect', { ...target, password: input.value, size: initialTerminalSize })
  input.value = ''
}
</script>

<template>
  <form class="connect" @submit.prevent="onConnectSubmit">
    <h1>{{ t('terminal.form.title') }}</h1>
    <div class="endpoint">
      <label>
        {{ t('terminal.form.address') }}
        <input v-model.trim="target.address" name="address" required spellcheck="false" />
      </label>
      <label class="port">
        {{ t('terminal.form.port') }}
        <input v-model.number="target.port" name="port" type="number" min="1" max="65535" required />
      </label>
    </div>
    <label>
      {{ t('terminal.form.user') }}
      <input v-model.trim="target.user" name="user" required spellcheck="false" />
    </label>
    <label>
      {{ t('terminal.form.password') }}
      <input
        ref="passwordInput"
        name="password"
        type="password"
        autocomplete="off"
        @input="isPasswordMissing = false"
      />
    </label>
    <p v-if="isPasswordMissing" class="failure" role="alert">
      {{ t('terminal.form.passwordMissing') }}
    </p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <button type="submit" :disabled="connecting">{{ submitText }}</button>
  </form>
</template>

<style scoped>
.connect {
  display: grid;
  gap: 14px;
  width: min(420px, 100% - 32px);
  margin: 0 auto;
  padding-top: 12vh;
}

h1 {
  margin: 0 0 6px;
  font-size: 20px;
  font-weight: 600;
}

.endpoint {
  display: flex;
  gap: 12px;
}

label {
  display: grid;
  flex: 1;
  gap: 4px;
  color: var(--text-muted);
}

.port {
  flex: 0 0 96px;
}

input {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
}

.failure {
  margin: 0;
  color: var(--danger);
  overflow-wrap: anywhere;
}

button {
  padding: 9px 14px;
  border: 0;
  border-radius: 6px;
  background: var(--accent);
  color: var(--accent-text);
  font-weight: 600;
}

button:disabled {
  opacity: 0.6;
}
</style>

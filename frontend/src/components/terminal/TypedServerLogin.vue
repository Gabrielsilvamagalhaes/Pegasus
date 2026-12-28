<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import { initialTerminalSize } from '../../types/terminal/initialSize'
import type { PasswordLogin, TerminalTarget } from '../../types/terminal/terminal'

const props = defineProps<{
  target: TerminalTarget
  connecting: boolean
  failure: CallFailure | null
}>()
const emit = defineEmits<{ connect: [login: PasswordLogin]; save: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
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
  const { address, port, user } = props.target
  emit('connect', { address, port, user, password: input.value, size: initialTerminalSize })
  input.value = ''
}

defineExpose({ focus: () => passwordInput.value?.focus() })
</script>

<template>
  <form class="login" @submit.prevent="onConnectSubmit">
    <p>{{ t('terminal.form.unsaved', { ...target }) }}</p>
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
    <div class="actions">
      <button type="submit" class="primary" :disabled="connecting">{{ submitText }}</button>
      <button type="button" name="save-as-host" @click="emit('save')">
        {{ t('terminal.form.saveAsHost') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.login {
  display: grid;
  gap: 12px;
  padding: 16px;
  overflow-y: auto;
}

label {
  display: grid;
  gap: 6px;
}

label,
p:not(.failure) {
  color: var(--text-muted);
}

.actions {
  display: flex;
  gap: 10px;
}
</style>

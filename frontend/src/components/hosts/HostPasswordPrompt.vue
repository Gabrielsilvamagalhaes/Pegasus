<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { Host } from '../../types/hosts/host'

const props = defineProps<{
  host: Host
  connecting: boolean
  failure: CallFailure | null
  /** The session is open: the password is not asked for again. */
  connected: boolean
}>()
const emit = defineEmits<{ connect: [password: string]; show: []; cancel: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
// Read from the element on submit so the password never becomes reactive state.
const passwordInput = useTemplateRef<HTMLInputElement>('passwordInput')

const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
const submitText = computed(() =>
  t(props.connecting ? 'hosts.connect.connecting' : 'hosts.connect.submit'),
)

onMounted(() => passwordInput.value?.focus())

function onPasswordSubmit(): void {
  const input = passwordInput.value
  if (!input || props.connecting) return
  emit('connect', input.value)
  input.value = ''
}
</script>

<template>
  <form class="prompt" @submit.prevent="onPasswordSubmit">
    <h1>{{ t('hosts.connect.title', { name: host.name }) }}</h1>
    <p>{{ t('hosts.list.target', { ...host }) }}</p>
    <!-- No button takes the focus here: a key still being typed must not press it. -->
    <template v-if="connected">
      <p role="status">{{ t('hosts.connect.opened') }}</p>
      <div class="actions">
        <button type="button" name="show-session" @click="emit('show')">
          {{ t('hosts.connect.show') }}
        </button>
        <button type="button" name="cancel" @click="emit('cancel')">
          {{ t('hosts.connect.close') }}
        </button>
      </div>
    </template>
    <template v-else>
      <label>
        {{ t('hosts.connect.password') }}
        <input ref="passwordInput" name="host-password" type="password" autocomplete="off" />
      </label>
      <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
      <div class="actions">
        <button type="submit" :disabled="connecting">{{ submitText }}</button>
        <button type="button" name="cancel" :disabled="connecting" @click="emit('cancel')">
          {{ t('hosts.connect.cancel') }}
        </button>
      </div>
    </template>
  </form>
</template>

<style scoped>
.prompt {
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

label {
  display: grid;
  gap: 4px;
  color: var(--text-muted);
}

input {
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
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

<script setup lang="ts">
import { useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { reconnectSize, useReconnect } from '../../composables/reconnect/useReconnect'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import type { SessionTab } from '../../types/tabs/tab'
import ReconnectStatus from './ReconnectStatus.vue'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const service = injectRequired(terminalServiceKey)
const { connecting, failure, reconnect } = useReconnect(service, () => props.tab)
// Read from the element on submit so the password never becomes reactive state.
const passwordInput = useTemplateRef<HTMLInputElement>('passwordInput')

function onReconnectSubmit(): void {
  const input = passwordInput.value
  if (!input || connecting.value) return
  const { address, port, user, label } = props.tab
  const login = { address, port, user, label, password: input.value, size: reconnectSize }
  input.value = ''
  void reconnect(() => service.openWithPassword(login))
}
</script>

<template>
  <form @submit.prevent="onReconnectSubmit">
    <label>
      {{ t('reconnect.overlay.password', { user: tab.user }) }}
      <input ref="passwordInput" name="password" type="password" autocomplete="off" required />
    </label>
    <ReconnectStatus :connecting="connecting" :failure="failure" />
  </form>
</template>

<style scoped>
form,
label {
  display: grid;
  gap: 8px;
}

input {
  width: 100%;
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
}
</style>

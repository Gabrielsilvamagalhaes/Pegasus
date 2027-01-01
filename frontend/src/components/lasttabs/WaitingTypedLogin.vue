<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { useReconnect } from '../../composables/reconnect/useReconnect'
import { useTabName } from '../../composables/tabs/useTabName'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useWaitingTabStore } from '../../stores/lasttabs/useWaitingTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import { initialTerminalSize } from '../../types/terminal/initialSize'
import SecretPrompt from '../secretentry/SecretPrompt.vue'

/** Asks for the password of a server that was typed: nothing of it was kept. */
const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(terminalServiceKey)
const waiting = useWaitingTabStore()
const titleId = useId()
const { connecting, failure, reconnect } = useReconnect(service, () => props.tab)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const name = useTabName()(props.tab)
const entry = { id: `last-${props.tab.tabId}`, name }

// The password goes from the prompt to the service and is not kept.
async function answer(password: string): Promise<boolean> {
  const { tabId, address, port, user, label } = props.tab
  const directory = props.tab.waiting?.directory
  const login = { address, port, user, label, directory, password, size: initialTerminalSize }
  const isConnected = await reconnect(() => service.openWithPassword(login))
  if (isConnected) waiting.stopAsking(tabId)
  return isConnected
}

async function dismiss(): Promise<boolean> {
  waiting.stopAsking(props.tab.tabId)
  return true
}
</script>

<template>
  <SecretPrompt
    :aria-labelledby="titleId"
    :entry="entry"
    :label="t('lasttabs.login.password')"
    :submit-text="t(connecting ? 'lasttabs.login.connecting' : 'lasttabs.login.submit')"
    :cancel-text="t('lasttabs.login.cancel')"
    :answering="connecting"
    :answer="answer"
    :dismiss="dismiss"
    :takes-focus="() => true"
  >
    <h1 :id="titleId">{{ t('lasttabs.login.title', { name }) }}</h1>
    <p v-if="tab.label">{{ t('lasttabs.login.target', { ...tab }) }}</p>
    <p>{{ t('lasttabs.login.note') }}</p>
    <template #options>
      <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    </template>
  </SecretPrompt>
</template>

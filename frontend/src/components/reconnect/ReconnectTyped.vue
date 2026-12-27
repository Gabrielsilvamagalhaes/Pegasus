<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useReconnect } from '../../composables/reconnect/useReconnect'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import type { SessionTab } from '../../types/tabs/tab'
import { initialTerminalSize } from '../../types/terminal/initialSize'
import SecretPrompt from '../secretentry/SecretPrompt.vue'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(terminalServiceKey)
const { connecting, failure, reconnect } = useReconnect(service, () => props.tab)
// Asked for only after a click: an open prompt takes the keyboard of the window.
const asking = ref(false)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const entry = { id: `reconnect-${props.tab.tabId}`, name: props.tab.label || props.tab.address }

// The password goes from the prompt to the service and is not kept.
function answer(password: string): Promise<boolean> {
  const { address, port, user, label } = props.tab
  const login = { address, port, user, label, password, size: initialTerminalSize }
  return reconnect(() => service.openWithPassword(login))
}

async function dismiss(): Promise<boolean> {
  asking.value = false
  return true
}
</script>

<template>
  <button v-if="!asking" type="button" name="reconnect" @click="asking = true">
    {{ t('reconnect.overlay.submit') }}
  </button>
  <SecretPrompt
    v-else
    :entry="entry"
    :label="t('reconnect.overlay.password', { user: tab.user })"
    :submit-text="t(connecting ? 'reconnect.overlay.connecting' : 'reconnect.overlay.submit')"
    :cancel-text="t('reconnect.overlay.cancel')"
    :answering="connecting"
    :answer="answer"
    :dismiss="dismiss"
    :takes-focus="() => true"
  >
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </SecretPrompt>
</template>

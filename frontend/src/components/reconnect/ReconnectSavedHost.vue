<script setup lang="ts">
import { hostPlace } from '../../composables/hosts/hostPlace'
import { useReconnect } from '../../composables/reconnect/useReconnect'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { SessionTab } from '../../types/tabs/tab'
import { initialTerminalSize } from '../../types/terminal/initialSize'
import ReconnectStatus from './ReconnectStatus.vue'

const props = defineProps<{ tab: SessionTab }>()

const credentials = useCredentialStore()
const hosts = useHostStore()
const service = injectRequired(credentialServiceKey)
const { connecting, failure, reconnect } = useReconnect(
  injectRequired(terminalServiceKey),
  () => props.tab,
)

function onReconnectSubmit(): void {
  const { hostId, sessionId } = props.tab
  // Leaving the host earlier must not dismiss the question asked now.
  credentials.returnToHost(hostId)
  void reconnect(
    () => service.reopenHost(hostId, initialTerminalSize, sessionId),
    hostPlace(hosts.hosts, hostId),
  )
}
</script>

<template>
  <form @submit.prevent="onReconnectSubmit">
    <ReconnectStatus :connecting="connecting" :failure="failure" />
  </form>
</template>

<style scoped>
form {
  display: grid;
  gap: 8px;
}
</style>

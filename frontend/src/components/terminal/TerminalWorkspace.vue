<script setup lang="ts">
import { useTerminalConnection } from '../../composables/terminal/useTerminalConnection'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import ConnectForm from './ConnectForm.vue'
import SessionBar from './SessionBar.vue'
import TerminalPane from './TerminalPane.vue'

const { session, connecting, failure, connect, disconnect, startOver } = useTerminalConnection(
  injectRequired(terminalServiceKey),
)
</script>

<template>
  <div v-if="session" class="workspace">
    <SessionBar :session="session" @disconnect="disconnect" @start-over="startOver" />
    <TerminalPane :key="session.id" class="terminal" :session-id="session.id" />
  </div>
  <ConnectForm v-else :connecting="connecting" :failure="failure" @connect="connect" />
</template>

<style scoped>
.workspace {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.terminal {
  flex: 1;
  min-height: 0;
}
</style>

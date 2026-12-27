<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useHostSession } from '../../composables/hosts/useHostSession'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import SessionBar from '../terminal/SessionBar.vue'
import TerminalPane from '../terminal/TerminalPane.vue'
import HostPasswordPrompt from './HostPasswordPrompt.vue'

defineProps<{ inert: boolean }>()

const { t } = useI18n()
const {
  session,
  requested,
  connecting,
  waitingFor,
  failure,
  connectWith,
  cancel,
  disconnect,
  startOver,
} = useHostSession(injectRequired(terminalServiceKey))
</script>

<template>
  <div v-if="session" class="host-layer live" :inert="inert">
    <SessionBar :session="session" @disconnect="disconnect" @start-over="startOver" />
    <p v-if="requested" class="waiting" role="status">
      <span>{{ t('hosts.connect.busy', { name: requested.name }) }}</span>
      <button type="button" name="dismiss" @click="cancel">{{ t('hosts.connect.cancel') }}</button>
    </p>
    <TerminalPane :key="session.id" class="terminal" :session-id="session.id" />
  </div>
  <div v-else-if="requested" class="host-layer" :inert="inert">
    <HostPasswordPrompt
      :key="requested.id"
      :host="requested"
      :connecting="connecting"
      :waiting-for="waitingFor"
      :failure="failure"
      @connect="connectWith"
      @cancel="cancel"
    />
  </div>
</template>

<style scoped>
.live {
  display: flex;
  flex-direction: column;
}

.waiting {
  display: flex;
  gap: 12px;
  margin: 0;
  padding: 6px 10px;
}

.terminal {
  flex: 1;
  min-height: 0;
}
</style>

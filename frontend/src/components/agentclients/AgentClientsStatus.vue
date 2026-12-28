<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentClients } from '../../composables/agentclients/useAgentClients'
import type { AgentClientsService } from '../../services/agentclients/agentClientsService'
import AgentClientList from './AgentClientList.vue'

const props = defineProps<{ service: AgentClientsService }>()

const { t } = useI18n()
const clients = useAgentClients(props.service)
const isOpen = ref(false)
const count = computed(() => clients.value?.length ?? 0)
</script>

<template>
  <!-- Agents come and go by themselves, so nothing here opens or takes the focus
       unless the user presses the button. -->
  <template v-if="clients">
    <button
      type="button"
      name="toggle-agent-clients"
      :class="{ connected: count }"
      :aria-expanded="isOpen"
      @click="isOpen = !isOpen"
    >
      {{ t('agentclients.connected', { count }) }}
    </button>
    <AgentClientList v-if="isOpen" :clients="clients" />
  </template>
</template>

<style scoped>
button {
  margin: 4px 12px;
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

.connected {
  color: var(--accent);
}
</style>

<script setup lang="ts">
import { useAgentClients } from '../../composables/agentclients/useAgentClients'
import type { AgentClientsService } from '../../services/agentclients/agentClientsService'
import AgentClientList from './AgentClientList.vue'

const props = defineProps<{ service: AgentClientsService }>()

const clients = useAgentClients(props.service)
</script>

<template>
  <AgentClientList v-if="clients" :clients="clients" />
</template>

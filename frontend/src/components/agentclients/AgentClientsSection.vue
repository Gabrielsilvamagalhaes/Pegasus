<script setup lang="ts">
import { inject } from 'vue'
import { agentClientsServiceKey } from '../../services/agentclients/agentClientsService'
import AgentClientsStatus from './AgentClientsStatus.vue'

// Optional: a window built without the service shows no button and still works.
const service = inject(agentClientsServiceKey, null)
</script>

<template>
  <AgentClientsStatus v-if="service" :service="service" />
</template>

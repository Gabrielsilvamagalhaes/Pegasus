<script setup lang="ts">
import { inject } from 'vue'
import { agentAccessServiceKey } from '../../services/agentaccess/agentAccessService'
import type { Host } from '../../types/hosts/host'
import AgentAccessToggle from './AgentAccessToggle.vue'

defineProps<{ host: Host | null }>()

// Optional, unlike other services: this section is part of every host form, and
// a form without it still works, with the host closed to the agent.
const service = inject(agentAccessServiceKey, null)
</script>

<template>
  <AgentAccessToggle v-if="service" :host="host" :service="service" />
</template>

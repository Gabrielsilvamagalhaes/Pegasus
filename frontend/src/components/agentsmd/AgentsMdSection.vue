<script setup lang="ts">
import { inject } from 'vue'
import { agentsMdServiceKey } from '../../services/agentsmd/agentsMdService'
import type { Host } from '../../types/hosts/host'
import AgentsMdSummary from './AgentsMdSummary.vue'

defineProps<{ host: Host | null }>()

// Optional, as in the other settings sections: an editor mounted by itself
// works without this one.
const service = inject(agentsMdServiceKey, null)
</script>

<template>
  <!-- A host has an AGENTS.md once it is saved. -->
  <AgentsMdSummary v-if="service && host" :key="host.id" :host="host" :service="service" />
</template>

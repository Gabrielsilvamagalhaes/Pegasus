<script setup lang="ts">
import { useAgentTabClosing } from '../../composables/agenttab/useAgentTabClosing'
import { agentTabServiceKey } from '../../services/agenttab/agentTabService'
import { injectRequired } from '../../services/injectRequired'
import type { SessionTab } from '../../types/tabs/tab'
import TabControlSymbol from './TabControlSymbol.vue'

const props = defineProps<{ tab: SessionTab }>()

useAgentTabClosing(injectRequired(agentTabServiceKey), () => props.tab)
</script>

<template>
  <!-- A lost connection has a symbol of its own in this place. Keyed: who controlled
       the last session of the tab says nothing about this one. -->
  <TabControlSymbol
    v-if="tab.endReason !== 'connection_lost'"
    :key="tab.sessionId"
    :session-id="tab.sessionId"
    :opener="tab.opener"
  />
</template>

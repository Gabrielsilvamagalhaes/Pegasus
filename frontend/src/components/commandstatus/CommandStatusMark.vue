<script setup lang="ts">
import type { SessionTab } from '../../types/tabs/tab'
import WaitingCommandMark from './WaitingCommandMark.vue'

defineProps<{ tab: SessionTab }>()
</script>

<template>
  <!-- Keyed: a command of the last session of the tab says nothing about this one. -->
  <WaitingCommandMark
    v-if="tab.opener === 'agent' && !tab.endReason"
    :key="tab.sessionId"
    :session-id="tab.sessionId"
  />
</template>

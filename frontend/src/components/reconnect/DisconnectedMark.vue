<script setup lang="ts">
import type { SessionTab } from '../../types/tabs/tab'
import LostConnectionSymbol from './LostConnectionSymbol.vue'

// Only a connection that broke is marked: an exit or a Disconnect was asked for.
defineProps<{ tab: SessionTab }>()
</script>

<template>
  <LostConnectionSymbol v-if="tab.endReason === 'connection_lost'" :session-id="tab.sessionId" />
</template>

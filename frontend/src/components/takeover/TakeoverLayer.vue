<script setup lang="ts">
import type { SessionTab } from '../../types/tabs/tab'
import TakeoverBanner from './TakeoverBanner.vue'

defineProps<{ tab: SessionTab }>()
</script>

<template>
  <!-- Keyed: who controlled the last session of the tab says nothing about this one. -->
  <TakeoverBanner
    v-if="tab.opener === 'agent' && !tab.endReason"
    :key="tab.sessionId"
    :session-id="tab.sessionId"
  />
</template>

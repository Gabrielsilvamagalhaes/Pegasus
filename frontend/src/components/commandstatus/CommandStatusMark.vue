<script setup lang="ts">
import type { SessionTab } from '../../types/tabs/tab'
import WaitingCommandMark from './WaitingCommandMark.vue'

defineProps<{ tab: SessionTab }>()
</script>

<template>
  <!-- Also in a tab of the user, who may share it. Keyed: a command of the last session
       of the tab says nothing about this one. -->
  <WaitingCommandMark
    v-if="!tab.endReason"
    :key="tab.sessionId"
    :session-id="tab.sessionId"
  />
</template>

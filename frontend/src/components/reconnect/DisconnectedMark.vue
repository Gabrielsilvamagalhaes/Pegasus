<script setup lang="ts">
import { computed } from 'vue'
import { isOver, useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import LostConnectionSymbol from './LostConnectionSymbol.vue'

// Only a connection that broke is marked: an exit or a Disconnect was asked for.
const props = defineProps<{ tab: SessionTab }>()

const losses = useLostTabStore()
/** It may still come back by itself, so it is no alarm. */
const isCalm = computed(() => {
  const shown = losses.shownOf(props.tab.tabId)
  return shown !== null && !isOver(shown)
})
</script>

<template>
  <LostConnectionSymbol
    v-if="tab.endReason === 'connection_lost'"
    :session-id="tab.sessionId"
    :class="{ calm: isCalm }"
  />
</template>

<style scoped>
.mark.calm {
  color: var(--text-muted);
}
</style>

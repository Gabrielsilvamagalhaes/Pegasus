<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useSessionAgentName } from '../../composables/chatagents/useSessionAgentName'
import type { SessionTab } from '../../types/tabs/tab'

/** Names the agent of the chat that works in a tab, when there are several. */
const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const name = useSessionAgentName(() => props.tab.sessionId)
</script>

<template>
  <span v-if="name" class="agent-name" :title="t('chatagents.tab', { name })">{{ name }}</span>
</template>

<style scoped>
.agent-name {
  flex: none;
  color: var(--agent);
  font: 600 12px / 1.4 var(--font-ui);
}

/* Above the badge of a request, so that the name of the tab keeps the room. */
.agent-name:has(+ .approval-mark) {
  position: absolute;
  top: 5px;
  right: 8px;
  pointer-events: none;
}

:global(.agent-name + .approval-mark) {
  margin-top: 19px;
}
</style>

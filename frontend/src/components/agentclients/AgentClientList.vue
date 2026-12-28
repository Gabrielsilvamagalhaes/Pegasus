<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AgentClient } from '../../types/agentclients/agentClient'

defineProps<{ clients: readonly AgentClient[] }>()

/** Enough to find the agent in the audit log, which has the whole ID. */
const shownIdLength = 8

const { t } = useI18n()

function sinceText({ connectedAt }: AgentClient): string {
  return t('agentclients.since', { time: new Date(connectedAt).toLocaleString() })
}

function sessionsText({ sessions }: AgentClient): string {
  return t('agentclients.sessions', { count: sessions }, sessions)
}
</script>

<template>
  <section class="agent-clients" :aria-label="t('agentclients.title')">
    <p v-if="!clients.length">{{ t('agentclients.none') }}</p>
    <ul v-else>
      <li v-for="client in clients" :key="client.id" :data-agent-client="client.id">
        <strong>{{ t('agentclients.agent', { id: client.id.slice(0, shownIdLength) }) }}</strong>
        <span data-field="since">{{ sinceText(client) }}</span>
        <span data-field="sessions">{{ sessionsText(client) }}</span>
      </li>
    </ul>
    <p>{{ t('agentclients.ownership') }}</p>
  </section>
</template>

<style scoped>
/* It takes room of its own instead of covering a question to the user. */
.agent-clients {
  max-height: 30vh;
  padding: 8px 12px;
  overflow-y: auto;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

ul {
  margin: 0 0 8px;
  padding: 0;
  list-style: none;
}

li {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
}

p {
  margin: 0;
}

p,
span {
  color: var(--text-muted);
}
</style>

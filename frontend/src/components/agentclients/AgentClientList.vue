<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { shownAgentClient } from '../../composables/agentclients/shownAgentClient'
import type { AgentClient } from '../../types/agentclients/agentClient'

const props = defineProps<{ clients: readonly AgentClient[] }>()

const { t } = useI18n()
const rows = computed(() =>
  props.clients.map((client) => {
    const { id, since, sessions } = shownAgentClient(client)
    return {
      key: client.id,
      name: t('agentclients.agent', { id }),
      since: t('agentclients.since', { time: since }),
      sessions: t('agentclients.sessions', { count: sessions }, sessions),
    }
  }),
)
</script>

<template>
  <section class="agent-clients" :aria-label="t('agentclients.title')">
    <h2>{{ t('agentclients.connected', { count: clients.length }) }}</h2>
    <p v-if="!clients.length">{{ t('agentclients.none') }}</p>
    <ul v-else>
      <li v-for="row in rows" :key="row.key" :data-agent-client="row.key">
        <strong>{{ row.name }}</strong>
        <span data-field="since">{{ row.since }}</span>
        <span data-field="sessions">{{ row.sessions }}</span>
      </li>
    </ul>
    <p>{{ t('agentclients.ownership') }}</p>
  </section>
</template>

<style scoped>
.agent-clients {
  display: grid;
  gap: 8px;
  padding-top: 14px;
  border-top: 1px solid var(--border);
}

ul {
  display: grid;
  gap: 6px;
  max-height: 30vh;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}

li {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
}

p,
span {
  color: var(--text-muted);
}
</style>

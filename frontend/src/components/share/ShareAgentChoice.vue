<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useAgentDescription } from '../../composables/share/useAgentDescription'
import type { AgentClient, AgentClientId } from '../../types/agentclients/agentClient'

defineProps<{ agents: readonly AgentClient[] }>()
const chosen = defineModel<AgentClientId>({ required: true })

const { t } = useI18n()
const describe = useAgentDescription()
</script>

<template>
  <p v-if="!agents.length" role="status">{{ t('share.agents.none') }}</p>
  <!-- With one agent there is nothing to choose. -->
  <fieldset v-else-if="agents.length > 1">
    <legend>{{ t('share.agents.choose') }}</legend>
    <label v-for="agent in agents" :key="agent.id">
      <input v-model="chosen" type="radio" name="share-agent" :value="agent.id" />
      {{ describe(agent) }}
    </label>
    <p>{{ t('share.agents.unsure') }}</p>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: grid;
  gap: 6px;
  margin: 0;
  border: 1px solid var(--border);
  border-radius: 6px;
}

label {
  display: flex;
  gap: 8px;
  align-items: baseline;
}

p {
  margin: 0;
  color: var(--text-muted);
}
</style>

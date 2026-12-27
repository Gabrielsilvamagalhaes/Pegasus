<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ShareAgent, ShareAgentId } from '../../types/share/share'

defineProps<{ agents: readonly ShareAgent[] }>()
const chosen = defineModel<ShareAgentId>({ required: true })

/** Enough to find the agent in the audit log. */
const shownIdLength = 8

const { t } = useI18n()

function describe({ id, connectedAt, sessions }: ShareAgent): string {
  const time = new Date(connectedAt).toLocaleTimeString()
  return t('share.agents.agent', { id: id.slice(0, shownIdLength), time, count: sessions }, sessions)
}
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

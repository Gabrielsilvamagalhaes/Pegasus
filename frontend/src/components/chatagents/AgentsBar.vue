<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AgentTeam, AgentView } from '../../composables/chatagents/useAgentViews'
import type { AgentsBarLook, ChatAgentNumber } from '../../types/chatagents/chatAgent'
import WindowIcon from '../icons/WindowIcon.vue'
import AgentRow from './AgentRow.vue'

/** The agents of the chat, one below the other, or in one line to leave room. */
defineProps<{ team: AgentTeam; look: AgentsBarLook }>()
const emit = defineEmits<{ open: []; select: [number: ChatAgentNumber]; close: [view: AgentView] }>()

const { t } = useI18n()
</script>

<template>
  <section class="agents" :class="look" :aria-label="t('chatagents.title')">
    <div v-if="look === 'full'" class="heading">
      <h3>{{ t('chatagents.title') }}</h3>
      <span class="badge">{{ t('chatagents.experimental') }}</span>
      <span v-if="team.limit" class="limit">{{ t('chatagents.limit', { max: team.limit }) }}</span>
      <button v-else type="button" class="quiet open" name="open-agent" @click="emit('open')">
        <WindowIcon name="plus" :size="14" />
        {{ t('chatagents.open') }}
      </button>
    </div>
    <ul>
      <AgentRow
        v-for="view in team.views"
        :key="view.number"
        :view="view"
        :is-short="look === 'minimal'"
        :can-close="view.isFront && team.views.length > 1"
        @select="emit('select', view.number)"
        @close="emit('close', view)"
      />
    </ul>
    <button
      v-if="look === 'minimal' && !team.limit"
      type="button"
      class="icon quiet"
      name="open-agent"
      :aria-label="t('chatagents.open')"
      :title="t('chatagents.open')"
      @click="emit('open')"
    >
      <WindowIcon name="plus" :size="15" />
    </button>
  </section>
</template>

<style scoped>
.agents {
  display: grid;
  flex: none;
  gap: 2px;
  padding: 6px;
  border-bottom: 1px solid var(--border);
}

/* A low window keeps room for the chat. */
.full {
  max-height: 45%;
  overflow-y: auto;
}

.heading {
  display: flex;
  gap: 8px;
  align-items: center;
  min-height: 28px;
  padding-left: 8px;
}

h3 {
  margin: 0;
  color: var(--text-muted);
  font: 600 12.5px / 1.4 var(--font-ui);
}

.badge {
  border-color: var(--field-border);
  color: var(--text-muted);
}

.open,
.limit {
  margin-left: auto;
}

.open {
  gap: 5px;
  min-height: 26px;
  padding: 0 8px;
  font-size: 12.5px;
}

.limit {
  padding-right: 8px;
  color: var(--text-muted);
  font-size: 12px;
}

ul {
  display: grid;
  gap: 2px;
  min-width: 0;
  padding: 0;
  list-style: none;
}

.minimal {
  display: flex;
  align-items: center;
  height: 36px;
  padding: 0 4px;
}

.minimal ul {
  display: flex;
  flex: 1;
}

.minimal > .icon {
  width: 26px;
  min-height: 26px;
}
</style>

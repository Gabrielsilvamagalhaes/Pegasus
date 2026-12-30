<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AgentView } from '../../composables/chatagents/useAgentViews'
import WindowIcon from '../icons/WindowIcon.vue'
import AgentStateMark from './AgentStateMark.vue'

/** One agent in the bar: a row with its work, or in short only its state and name. */
defineProps<{ view: AgentView; isShort: boolean; canClose: boolean }>()
const emit = defineEmits<{ select: []; close: [] }>()

const { t } = useI18n()
</script>

<template>
  <li :class="{ front: view.isFront, short: isShort }">
    <button
      type="button"
      class="quiet agent"
      name="select-agent"
      :aria-current="view.isFront"
      :aria-label="isShort ? t('chatagents.whole', { ...view, state: view.stateText }) : undefined"
      :title="isShort ? t('chatagents.whole', { ...view, state: view.stateText }) : undefined"
      @click="emit('select')"
    >
      <AgentStateMark :state="view.state" />
      <strong v-if="isShort">{{ view.name }}</strong>
      <span v-else class="lines">
        <span class="first">
          <strong>{{ view.name }}</strong>
          <span class="note" :class="{ asking: view.state === 'asking' }">{{ view.stateText }}</span>
        </span>
        <span class="note job">{{ view.job }}</span>
      </span>
    </button>
    <button
      v-if="canClose"
      type="button"
      class="icon quiet close"
      name="close-agent"
      :aria-label="t('chatagents.closeOne', { name: view.name })"
      :title="t('chatagents.closeOne', { name: view.name })"
      @click="emit('close')"
    >
      <WindowIcon name="close" :size="isShort ? 12 : 14" />
    </button>
  </li>
</template>

<style scoped>
li {
  display: flex;
  align-items: center;
  min-width: 0;
  border-radius: var(--radius);
}

.front {
  background: var(--surface-selected);
}

.agent {
  flex: 1;
  gap: 9px;
  justify-content: start;
  min-width: 0;
  min-height: 40px;
  padding: 3px 8px;
  font-weight: 400;
  text-align: left;
}

li button:focus-visible {
  outline-offset: -2px;
}

.lines {
  display: grid;
  flex: 1;
  min-width: 0;
}

.first {
  display: flex;
  gap: 8px;
  align-items: baseline;
  justify-content: space-between;
}

strong {
  flex: none;
  font-weight: 600;
}

.note {
  overflow: hidden;
  color: var(--text-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.note.asking {
  color: var(--agent);
}

.close {
  width: 26px;
  min-height: 26px;
  margin-right: 4px;
}

.short .agent {
  gap: 3px;
  min-height: 28px;
  padding: 0 5px;
  color: var(--text-muted);
}

.short .mark {
  width: 13px;
}

.short.front .agent {
  color: var(--text);
}

.short strong {
  flex: 0 1 auto;
  overflow: hidden;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.short .close {
  width: 18px;
  min-height: 24px;
  margin-right: 1px;
}
</style>

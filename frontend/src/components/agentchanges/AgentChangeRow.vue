<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { fileNameOf, folderOf } from '../../composables/agentchanges/changeWords'
import { useMomentText } from '../../composables/agentchanges/useMomentText'
import type { AgentChange } from '../../types/agentchanges/agentChange'
import ChangeCount from '../linediff/ChangeCount.vue'

/** One changed file in the list. */
const props = defineProps<{ change: AgentChange; selected: boolean }>()
const emit = defineEmits<{ select: [] }>()

const { t } = useI18n()
const momentOf = useMomentText()
const state = computed(() => {
  if (props.change.undone) return 'undone'
  if (!props.change.canTurn) return 'missing'
  return props.change.created ? 'created' : ''
})
</script>

<template>
  <li>
    <button
      type="button"
      class="quiet row"
      :data-change="change.id"
      :aria-current="selected"
      @click="emit('select')"
    >
      <span class="line">
        <span class="name" :class="{ undone: change.undone }">{{ fileNameOf(change.path) }}</span>
        <ChangeCount v-if="change.hasLines" :added="change.added" :removed="change.removed" />
      </span>
      <span class="folder">{{ folderOf(change.path) }}</span>
      <span class="line">
        <span>{{
          t('agentchanges.place', { host: change.hostName, moment: momentOf(change.at) })
        }}</span>
        <span v-if="state" class="state">{{ t(`agentchanges.state.${state}`) }}</span>
      </span>
    </button>
  </li>
</template>

<style scoped>
.row {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 2px;
  justify-items: stretch;
  width: 100%;
  padding: 9px 12px;
  border-radius: 8px;
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 400;
  text-align: left;
}

.row[aria-current="true"] {
  background: var(--surface-selected);
}

.line {
  display: flex;
  gap: 10px;
  justify-content: space-between;
  min-width: 0;
}

.name {
  overflow: hidden;
  color: var(--text);
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.undone {
  text-decoration: line-through;
}

.folder {
  overflow: hidden;
  font-family: var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.state {
  flex: none;
}
</style>

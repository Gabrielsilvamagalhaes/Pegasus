<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { FolderTurns } from '../../composables/agentchanges/changeEntries'
import type { TurnDirection } from '../../types/agentchanges/agentChange'

/** Undo and redo of a copied folder: both while only a part of it is undone. */
const props = defineProps<{
  turns: FolderTurns
  running: TurnDirection | null
  busy: boolean
}>()
const emit = defineEmits<{ turn: [direction: TurnDirection]; connect: [] }>()

const { t } = useI18n()
const textOf = (direction: TurnDirection): string =>
  t(`agentchanges.${props.running === direction ? `${direction}ing` : `folder.${direction}Folder`}`)
</script>

<template>
  <div v-if="turns.reach === 'connected'" class="turns">
    <button
      v-for="direction in turns.directions"
      :key="direction"
      type="button"
      :name="`${direction}-folder`"
      :disabled="busy || running !== null"
      @click="emit('turn', direction)"
    >
      {{ textOf(direction) }}
    </button>
  </div>
  <button
    v-else-if="turns.reach === 'saved' && turns.directions[0]"
    type="button"
    name="connect-to-turn"
    @click="emit('connect')"
  >
    {{ t(`agentchanges.connect.${turns.directions[0]}`) }}
  </button>
</template>

<style scoped>
.turns {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 8px;
}
</style>

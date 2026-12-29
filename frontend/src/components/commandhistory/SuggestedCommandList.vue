<script setup lang="ts">
import SuggestedCommandRow from './SuggestedCommandRow.vue'

/** `edited` is the command that is being changed. `canAdd` is for those that only ran. */
defineProps<{
  name: string
  commands: readonly string[]
  edited: string | null
  canAdd?: boolean
}>()
const emit = defineEmits<{
  edit: [command: string | null]
  save: [old: string, command: string]
  remove: [command: string]
  add: [command: string]
}>()
</script>

<template>
  <ul v-if="commands.length" :data-list="name">
    <SuggestedCommandRow
      v-for="command in commands"
      :key="command"
      :command="command"
      :is-edited="command === edited"
      :can-add="canAdd"
      @edit="emit('edit', command)"
      @cancel="emit('edit', null)"
      @save="(changed) => emit('save', command, changed)"
      @remove="emit('remove', command)"
      @add="emit('add', command)"
    />
  </ul>
</template>

<style scoped>
ul {
  min-width: 0;
  padding: 0;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  list-style: none;
}
</style>

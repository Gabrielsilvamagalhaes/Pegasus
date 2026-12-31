<script setup lang="ts">
import { computed, ref } from 'vue'
import { shownText } from '../../services/files/shownText'
import type { FileRowFacts } from '../../types/linediff/fileRow'
import WindowIcon from '../icons/WindowIcon.vue'
import FileFactsLine from './FileFactsLine.vue'

/** One file in a list. With `opens` a click shows the slot under it. */
const props = defineProps<{ facts: FileRowFacts; opens?: boolean }>()

const isOpen = ref(false)
const name = computed(() => shownText(props.facts.name))
</script>

<template>
  <li>
    <button
      v-if="opens"
      type="button"
      class="file quiet"
      :aria-expanded="isOpen"
      :data-file="name"
      @click="isOpen = !isOpen"
    >
      <WindowIcon :name="isOpen ? 'chevronDown' : 'chevronRight'" :size="14" />
      <FileFactsLine :facts="facts" />
    </button>
    <div v-else class="file still" :data-file="name"><FileFactsLine :facts="facts" /></div>
    <div v-if="isOpen"><slot /></div>
  </li>
</template>

<style scoped>
li:not(:last-child) {
  border-bottom: 1px solid var(--surface-selected);
}

.file {
  display: flex;
  gap: 4px 8px;
  align-items: center;
  justify-content: flex-start;
  width: 100%;
  min-height: 34px;
  padding: 5px 12px 5px 10px;
  border-radius: 0;
  color: var(--text);
  font-weight: 400;
  text-align: left;
}

/* In line with the names of those that open. */
.still {
  padding-left: 32px;
}

@media (max-width: 760px) {
  .file {
    flex-wrap: wrap;
  }
}
</style>

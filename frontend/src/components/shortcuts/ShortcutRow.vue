<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { KeyCombination } from '../../types/shortcuts/shortcut'
import WindowIcon from '../icons/WindowIcon.vue'

/** One action with its combinations. */
defineProps<{
  name: string
  combinations: readonly KeyCombination[]
  isChanged: boolean
  /** The place that was just saved, or null. */
  savedIndex: number | null
}>()
const emit = defineEmits<{ record: [index: number]; restore: [] }>()

const { t } = useI18n()
</script>

<template>
  <li>
    <span class="name">{{ name }}</span>
    <span class="keys">
      <button
        v-if="isChanged"
        type="button"
        class="icon"
        name="restore-shortcut"
        :aria-label="t('shortcuts.restore', { name })"
        :title="t('shortcuts.restoreTitle')"
        @click="emit('restore')"
      >
        <WindowIcon name="history" :size="16" />
      </button>
      <button
        v-for="(combination, index) in combinations"
        :key="combination"
        type="button"
        class="combination"
        name="change-shortcut"
        :class="{ saved: savedIndex === index }"
        :aria-label="t('shortcuts.change', { name, keys: combination })"
        @click="emit('record', index)"
      >
        {{ combination }}
      </button>
      <button
        type="button"
        class="icon"
        name="add-shortcut"
        :aria-label="t('shortcuts.add', { name })"
        :title="t('shortcuts.addTitle')"
        @click="emit('record', combinations.length)"
      >
        <WindowIcon name="plus" :size="16" />
      </button>
    </span>
  </li>
</template>

<style scoped>
li {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 16px;
  align-items: center;
  min-height: 42px;
  padding: 5px 0;
  border-top: 1px solid var(--surface-selected);
}

.keys {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  justify-content: flex-end;
}

.icon {
  width: 28px;
  min-height: 28px;
}

.combination {
  min-height: 28px;
  padding: 0 10px;
  border-color: var(--border);
  border-radius: 7px;
  background: var(--surface-raised);
  font: 400 12px / 1.4 var(--font-terminal);
}

.combination:hover {
  background: var(--surface-selected);
}

.saved {
  animation: shortcut-saved 1.4s ease-out;
}

@keyframes shortcut-saved {
  from {
    background: var(--you);
    color: var(--text-on-color);
  }
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  li {
    grid-template-columns: minmax(0, 1fr);
    gap: 8px;
  }

  .keys {
    justify-content: flex-start;
  }
}

@media (prefers-reduced-motion: reduce) {
  .saved {
    animation: none;
  }
}
</style>

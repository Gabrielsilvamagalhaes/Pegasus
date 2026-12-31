<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { FolderListName, FolderToCopy } from '../../types/transfer/folder'

/** Chooses which files of a folder are listed, each with how many there are. */
defineProps<{ folder: FolderToCopy; names: FolderListName[] }>()
const chosen = defineModel<FolderListName>({ required: true })

const { t } = useI18n()
</script>

<template>
  <fieldset :aria-label="t('transfer.folder.lists.title')">
    <button
      v-for="name in names"
      :key="name"
      type="button"
      class="quiet"
      :name="`list-${name}`"
      :aria-pressed="chosen === name"
      @click="chosen = name"
    >
      {{ t(`transfer.folder.lists.${name}`) }}
      <span class="number">{{ folder[name].length.toLocaleString() }}</span>
    </button>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 4px;
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

button {
  gap: 8px;
  min-height: 28px;
  padding: 0 11px;
  font-size: 13px;
}

button[aria-pressed="true"] {
  border-color: var(--border);
  background: var(--surface-selected);
}

.number {
  color: var(--text-muted);
  font: 12px / 1.5 var(--font-terminal);
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { SavedQuery } from '../../types/database/queryBook'
import WindowIcon from '../icons/WindowIcon.vue'

/** One saved query in the sidebar. */
defineProps<{ query: SavedQuery; isShown: boolean }>()
const emit = defineEmits<{ pick: []; edit: []; delete: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="row" :data-saved-query="query.id">
    <button
      type="button"
      class="quiet open"
      name="open-saved-query"
      :aria-current="isShown"
      :title="query.name"
      @click="emit('pick')"
    >
      <WindowIcon name="promptLine" :size="15" />
      <span class="name">{{ query.name }}</span>
      <span v-if="query.inAll" class="all" :title="t('querybook.inAll')">
        <WindowIcon name="globe" :size="14" :label="t('querybook.inAll')" />
      </span>
    </button>
    <div class="actions">
      <button
        type="button"
        class="icon"
        name="edit-saved-query"
        :aria-label="t('querybook.edit', { name: query.name })"
        :title="t('querybook.edit', { name: query.name })"
        @click="emit('edit')"
      >
        <WindowIcon name="pencil" :size="14" />
      </button>
      <button
        type="button"
        class="icon"
        name="delete-saved-query"
        :aria-label="t('querybook.delete', { name: query.name })"
        :title="t('querybook.delete', { name: query.name })"
        @click="emit('delete')"
      >
        <WindowIcon name="trash" :size="14" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.row {
  position: relative;
}

.open {
  justify-content: flex-start;
  width: 100%;
  min-height: 30px;
  padding: 0 10px;
  font-weight: 400;
}

.open[aria-current="true"] {
  background: var(--surface-selected);
}

.open svg {
  color: var(--text-muted);
}

.name {
  flex: 1;
  overflow: hidden;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.all {
  display: flex;
}

/* They stay in the page while they are not seen, so that the Tab key finds them. */
.actions {
  position: absolute;
  top: 2px;
  right: 4px;
  display: flex;
  opacity: 0;
}

.actions button {
  width: 26px;
  min-height: 26px;
}

.row:is(:hover, :focus-within) .actions {
  opacity: 1;
}

.row:is(:hover, :focus-within) .open {
  padding-right: 62px;
}
</style>

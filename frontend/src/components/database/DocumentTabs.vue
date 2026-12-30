<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { changeCount } from '../../services/database/tableEdits'
import type { DatabaseDocument, DatabaseLink } from '../../types/database/document'
import WindowIcon from '../icons/WindowIcon.vue'

/** A tab for each open table and query. */
defineProps<{ link: DatabaseLink; canAdd: boolean }>()
const emit = defineEmits<{ show: [id: string]; close: [document: DatabaseDocument]; add: [] }>()

const { t } = useI18n()
const nameOf = (open: DatabaseDocument) =>
  open.kind === 'table' ? open.ref.name : t('database.documents.query', { number: open.number })
const hasChanges = (open: DatabaseDocument) =>
  open.kind === 'table' && changeCount(open.edits) > 0
</script>

<template>
  <div class="strip">
    <div class="list" data-glass-thumb role="tablist" :aria-label="t('database.documents.title')">
      <div
        v-for="open in link.documents"
        :key="open.id"
        class="tab"
        data-glass-tab
        :class="{ shown: open.id === link.shownId }"
        @auxclick.middle.prevent="emit('close', open)"
      >
        <button
          type="button"
          class="open"
          role="tab"
          name="show-document"
          :aria-selected="open.id === link.shownId"
          :title="open.kind === 'table' ? `${open.ref.database}.${open.ref.name}` : undefined"
          @click="emit('show', open.id)"
        >
          <WindowIcon :name="open.kind === 'table' ? 'table' : 'promptLine'" :size="15" />
          <span class="title">{{ nameOf(open) }}</span>
          <span
            v-if="hasChanges(open)"
            class="dot"
            role="img"
            :aria-label="t('database.documents.changed')"
            :title="t('database.documents.changed')"
          />
        </button>
        <button
          type="button"
          class="icon close"
          name="close-document"
          :aria-label="t('database.documents.close', { name: nameOf(open) })"
          :title="t('database.documents.close', { name: nameOf(open) })"
          @click="emit('close', open)"
        >
          <WindowIcon name="close" :size="14" />
        </button>
      </div>
      <button
        type="button"
        class="quiet small add"
        name="add-query"
        :disabled="!canAdd"
        @click="emit('add')"
      >
        <WindowIcon name="plus" :size="15" />
        {{ t('database.documents.addQuery') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.strip {
  flex: none;
  height: 38px;
  background: var(--surface-raised);
}

.list {
  display: flex;
  height: 100%;
  overflow-x: auto;
  scrollbar-width: none;
}

.tab {
  display: flex;
  flex: none;
  align-items: center;
  max-width: 240px;
  padding-right: 4px;
}

.shown {
  background: var(--surface);
}

.open {
  flex: 1;
  height: 100%;
  min-width: 0;
  padding: 0 4px 0 14px;
  border: 0;
  border-radius: 0;
}

.open:focus-visible {
  outline-offset: -2px;
}

.open svg {
  color: var(--text-muted);
}

.title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dot {
  flex: none;
  width: 7px;
  height: 7px;
  border-radius: 4px;
  background: var(--you);
}

.close {
  width: 26px;
  min-height: 26px;
}

.add {
  align-self: center;
  margin: 0 4px;
  color: var(--text-muted);
  font-size: 13px;
}
</style>

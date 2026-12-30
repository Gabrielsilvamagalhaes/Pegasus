<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TableEditing } from '../../composables/database/useTableEditing'
import type { TableDocument } from '../../types/database/document'
import type { FileFormat, RowSelection } from '../../types/database/table'
import WindowIcon from '../icons/WindowIcon.vue'
import RowFilterFields from './RowFilterFields.vue'
import SaveRowsMenu from './SaveRowsMenu.vue'

/** What the user can do with an open table. */
const props = defineProps<{ table: TableDocument; editing: TableEditing; canRead: boolean }>()
const emit = defineEmits<{
  select: [choice: Partial<RowSelection>]
  reload: []
  save: [format: FileFormat]
  copy: []
}>()

const { t } = useI18n()
const { canEdit, canSetNull, pickedRow } = props.editing
const parts = ['rows', 'structure'] as const
const table = props.table
const canDelete = computed(() => canEdit.value && pickedRow.value !== null)
</script>

<template>
  <div class="bar">
    <fieldset class="parts" data-glass-thumb :aria-label="t('database.table.parts')">
      <button
        v-for="part in parts"
        :key="part"
        type="button"
        class="quiet small"
        :name="`show-${part}`"
        :aria-pressed="table.part === part"
        @click="table.part = part"
      >
        {{ t(`database.table.${part}`) }}
      </button>
    </fieldset>
    <template v-if="table.part === 'rows'">
      <RowFilterFields
        v-if="table.shape"
        :selection="table.selection"
        :columns="table.shape.columns"
        @select="(choice) => emit('select', choice)"
      />
      <button v-if="canSetNull" type="button" name="set-null" @click="editing.setNull()">
        {{ t('database.table.setNull') }}
      </button>
      <button v-if="canDelete" type="button" name="delete-row" @click="editing.toggleDeletion()">
        <WindowIcon name="trash" :size="15" />
        {{ t(pickedRow === 'deleted' ? 'database.table.keepRow' : 'database.table.deleteRow') }}
      </button>
      <button v-if="canEdit" type="button" name="add-row" @click="editing.addRow()">
        <WindowIcon name="plus" :size="15" />
        {{ t('database.table.addRow') }}
      </button>
      <SaveRowsMenu
        name="save-rows"
        :text="t('database.saving.saveAs')"
        :disabled="!canRead"
        :title="t('database.table.saveTitle')"
        @save="(format) => emit('save', format)"
      />
    </template>
    <button v-else type="button" name="copy-create" :disabled="!canRead" @click="emit('copy')">
      <WindowIcon name="copy" :size="15" />
      {{ t('database.structure.copy') }}
    </button>
    <button
      type="button"
      class="icon"
      name="reload-table"
      :disabled="!canRead"
      :aria-label="t('database.table.reload')"
      :title="t('database.table.reload')"
      @click="emit('reload')"
    >
      <WindowIcon name="refresh" :size="16" />
    </button>
  </div>
</template>

<style scoped>
.bar {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
}

.parts {
  display: flex;
  flex: none;
  gap: 2px;
  padding: 2px;
  border-radius: 8px;
  background: var(--surface-raised);
}

.parts button {
  border-radius: 6px;
  font-size: 13px;
}

.parts button[aria-pressed="true"] {
  background: var(--surface-selected);
}

.bar > button {
  min-height: 32px;
  padding: 0 12px;
}

.bar > .icon {
  padding: 0;
}

[name="copy-create"] {
  margin-left: auto;
}
</style>

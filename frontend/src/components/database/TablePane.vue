<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseDocuments } from '../../composables/database/useDatabaseDocuments'
import { useDatabasePlace } from '../../composables/database/useDatabasePlace'
import { useTableChanges } from '../../composables/database/useTableChanges'
import { useTableEditing } from '../../composables/database/useTableEditing'
import { useTableOutput } from '../../composables/database/useTableOutput'
import { isFiltered, useTableRows } from '../../composables/database/useTableRows'
import type { DatabaseService } from '../../services/database/databaseService'
import { gridColumnsOf, gridRowsOf } from '../../services/database/gridRows'
import { changeCount } from '../../services/database/tableEdits'
import type { DatabaseConnection } from '../../types/database/connection'
import type { CellPlace, DatabaseLink, TableDocument } from '../../types/database/document'
import ChangesBar from './ChangesBar.vue'
import ChangesReviewDialog from './ChangesReviewDialog.vue'
import FailureCard from './FailureCard.vue'
import RowGrid from './RowGrid.vue'
import TableStructure from './TableStructure.vue'
import TableToolbar from './TableToolbar.vue'

/** An open table: its rows, which the user can change, and what it is made of. */
const props = defineProps<{
  link: DatabaseLink
  table: TableDocument
  connection: DatabaseConnection
  service: DatabaseService
}>()

const { t } = useI18n()
const { serverOf } = useDatabasePlace()
const { service, link, table } = props
const rows = useTableRows(service)
const documents = useDatabaseDocuments(service)
const editing = useTableEditing(table, () => props.connection.readOnly)
const changes = useTableChanges({ service, link, table, rows })
const output = useTableOutput(service, link, table)
defineExpose({ review: changes.review })

const isOpen = computed(() => link.state === 'open')
const count = computed(() => changeCount(table.edits))
const columns = computed(() => (table.shape ? gridColumnsOf(table.shape, table.selection) : []))
const shownRows = computed(() =>
  table.shape ? gridRowsOf(table.shape, table.rows, table.edits) : [],
)
const note = computed(() => {
  if (table.isView) return t('database.table.isView')
  return table.shape && !table.shape.key.length ? t('database.table.noKey') : ''
})
const emptyText = computed(() => {
  if (shownRows.value.length || table.failure) return ''
  if (table.isLoading) return t('database.table.loading')
  return t(isFiltered(table.selection) ? 'database.table.noMatch' : 'database.table.empty')
})

/** Up, down, and then the order of the key again. */
function onSort(column: string): void {
  const { sortBy, descending } = table.selection
  if (sortBy !== column) void rows.select(link, table, { sortBy: column, descending: false })
  else if (!descending) void rows.select(link, table, { descending: true })
  else void rows.select(link, table, { sortBy: '', descending: false })
}

function onFollow(place: CellPlace): void {
  const target = table.shape?.columns[place.column]?.pointsTo
  const value = shownRows.value.find(({ key }) => key === place.row)?.cells[place.column]?.text
  if (target && value !== undefined) {
    documents.showTable(link, target.table, { column: target.column, value })
  }
}

function onCopyCell(place: CellPlace): void {
  const cell = shownRows.value.find(({ key }) => key === place.row)?.cells[place.column]
  if (cell && !cell.note) void output.copyText(cell.text)
}
</script>

<template>
  <div class="pane">
    <TableToolbar
      :table="table"
      :editing="editing"
      :can-read="isOpen"
      @select="(choice) => rows.select(link, table, choice)"
      @reload="changes.loadAgain()"
      @save="output.saveRows()"
      @copy="output.copyCreateStatement()"
    />
    <FailureCard v-if="table.failure && isOpen" :failure="table.failure" :connection="connection">
      <button type="button" name="retry-table" @click="changes.loadAgain()">
        {{ t('database.changes.again') }}
      </button>
    </FailureCard>
    <template v-if="table.part === 'rows'">
      <p v-if="note" class="note">{{ note }}</p>
      <RowGrid
        :label="t('database.table.grid', { name: table.ref.name })"
        :columns="columns"
        :rows="shownRows"
        :picked="table.picked"
        :can-sort="isOpen"
        :can-type="editing.canType"
        @pick="(place) => (table.picked = place)"
        @sort="onSort"
        @write="editing.write"
        @follow="onFollow"
        @copy="onCopyCell"
      >
        <p v-if="emptyText" class="empty">{{ emptyText }}</p>
      </RowGrid>
    </template>
    <TableStructure v-else-if="table.shape" :shape="table.shape" :table-ref="table.ref" />
    <ChangesBar
      v-if="count"
      :count="count"
      :can-apply="isOpen && !connection.readOnly"
      @discard="changes.discard()"
      @review="changes.review()"
    />
    <ChangesReviewDialog
      :changes="changes"
      :count="count"
      :connection="connection"
      :place="serverOf(connection)"
      :has-transactions="table.shape?.hasTransactions ?? true"
    />
  </div>
</template>

<style scoped>
.pane {
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  min-height: 0;
}

.note {
  flex: none;
  padding: 8px 14px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

.empty {
  position: sticky;
  left: 0;
  padding: 18px 14px;
  color: var(--text-muted);
}
</style>

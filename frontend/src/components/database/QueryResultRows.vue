<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { resultRows } from '../../composables/database/useQueryRuns'
import { resultColumnsOf, resultRowsOf } from '../../services/database/gridRows'
import type { CellPlace } from '../../types/database/document'
import type { QueryResult } from '../../types/database/query'
import type { FileFormat } from '../../types/database/table'
import RowGrid from './RowGrid.vue'
import SaveRowsMenu from './SaveRowsMenu.vue'

/** What a query gave: rows, or how many it changed. */
const props = defineProps<{ result: QueryResult; canRead: boolean }>()
const emit = defineEmits<{ more: []; save: [format: FileFormat]; copy: [text: string] }>()

const { t, n } = useI18n()
const picked = shallowRef<CellPlace | null>(null)
const columns = computed(() => resultColumnsOf(props.result.columns))
const rows = computed(() => resultRowsOf(props.result.rows))
const summary = computed(() => {
  const { changed, milliseconds, statements } = props.result
  const hasRows = columns.value.length > 0
  const count = hasRows ? rows.value.length : changed
  const kind = hasRows ? 'rows' : 'changed'
  const text = t(`database.query.${kind}`, { count: n(count), time: n(milliseconds) }, count)
  return statements > 1 ? `${text}. ${t('database.query.ofLast', { count: statements })}` : text
})

function onCopy({ row, column }: CellPlace): void {
  const cell = rows.value.find(({ key }) => key === row)?.cells[column]
  if (cell && !cell.note) emit('copy', cell.text)
}
</script>

<template>
  <RowGrid
    v-if="columns.length"
    :label="t('database.query.result')"
    :columns="columns"
    :rows="rows"
    :picked="picked"
    @pick="(place) => (picked = place)"
    @copy="onCopy"
  />
  <div v-if="result.hasMore" class="cut">
    <p>
      <strong>{{ t('database.query.cut', { count: n(rows.length) }) }}</strong>
      {{ t('database.query.cutText') }}
    </p>
    <button v-if="canRead" type="button" name="load-more" @click="emit('more')">
      {{ t('database.query.more', { count: n(resultRows) }) }}
    </button>
    <SaveRowsMenu
      v-if="canRead"
      name="save-all"
      :text="t('database.saving.saveAll')"
      @save="(format) => emit('save', format)"
    />
  </div>
  <p class="summary" :class="{ alone: !columns.length }" role="status">{{ summary }}</p>
</template>

<style scoped>
.cut {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  padding: 8px 14px;
  border-top: 1px solid var(--border);
}

.cut p {
  flex: 1 1 280px;
}

.cut button {
  min-height: 32px;
  padding: 0 12px;
}

.summary {
  flex: none;
  padding: 7px 14px;
  border-top: 1px solid var(--border);
  color: var(--text-muted);
}

.alone {
  padding: 16px 14px;
  border-top: 0;
  color: var(--text);
}
</style>

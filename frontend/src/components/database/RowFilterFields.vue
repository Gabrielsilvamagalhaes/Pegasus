<script setup lang="ts">
import { computed, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Comparison, RowSelection, TableColumn } from '../../types/database/table'
import DropdownField from '../dropdown/DropdownField.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** Chooses the rows by one column. The value counts once the user stops typing. */
const props = defineProps<{ selection: RowSelection; columns: readonly TableColumn[] }>()
const emit = defineEmits<{ select: [choice: Partial<RowSelection>] }>()

const comparisons: readonly Comparison[] = [
  'is',
  'is_not',
  'contains',
  'more_than',
  'less_than',
  'is_null',
]
/** Long enough to type the next letter, in milliseconds. */
const pause = 400

const { t } = useI18n()
const column = computed(() => props.selection.column || props.columns[0]?.name || '')
const columnOptions = computed(() => props.columns.map(({ name }) => ({ value: name, text: name })))
const comparisonOptions = computed(() =>
  comparisons.map((value) => ({ value, text: t(`database.table.comparisons.${value}`) })),
)
const needsValue = computed(() => props.selection.comparison !== 'is_null')
const isFiltered = computed(() => !needsValue.value || props.selection.value !== '')
let timer: ReturnType<typeof setTimeout> | undefined

function choose(choice: Partial<RowSelection>): void {
  clearTimeout(timer)
  emit('select', { column: column.value, ...choice })
}

function onValueInput(event: Event): void {
  const { value } = event.target as HTMLInputElement
  clearTimeout(timer)
  timer = setTimeout(() => choose({ value }), pause)
}

function onValueChange(event: Event): void {
  const { value } = event.target as HTMLInputElement
  if (value !== props.selection.value) choose({ value })
}
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="filter">
    <DropdownField
      class="column"
      name="filter-column"
      :label="t('database.table.column')"
      :options="columnOptions"
      :value="column"
      @choose="choose({ column: $event })"
    />
    <DropdownField
      class="comparison"
      name="filter-comparison"
      :label="t('database.table.comparison')"
      :options="comparisonOptions"
      :value="selection.comparison"
      @choose="choose({ comparison: $event })"
    />
    <input
      v-if="needsValue"
      name="filter-value"
      spellcheck="false"
      :aria-label="t('database.table.valueLabel')"
      :placeholder="t('database.table.value')"
      :value="selection.value"
      @input="onValueInput"
      @change="onValueChange"
    />
    <button
      v-if="isFiltered"
      type="button"
      class="icon"
      name="clear-filter"
      :aria-label="t('database.table.clear')"
      :title="t('database.table.clear')"
      @click="choose({ column: '', comparison: 'is', value: '' })"
    >
      <WindowIcon name="close" :size="15" />
    </button>
  </div>
</template>

<style scoped>
.filter {
  --dropdown-height: 32px;

  display: flex;
  flex: 1 1 260px;
  gap: 6px;
  align-items: center;
  min-width: 0;
}

input {
  min-width: 0;
  min-height: 32px;
}

.column {
  flex: 0 1 130px;
}

.comparison {
  flex: 0 1 132px;
}

input {
  flex: 0 1 200px;
}
</style>

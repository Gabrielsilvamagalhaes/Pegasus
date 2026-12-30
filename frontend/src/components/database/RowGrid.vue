<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGridKeys } from '../../composables/database/useGridKeys'
import { useGridTyping } from '../../composables/database/useGridTyping'
import { useRowWindow } from '../../composables/files/useRowWindow'
import { gridWidths } from '../../services/database/gridRows'
import type { CellPlace } from '../../types/database/document'
import type { GridColumn, GridRow } from '../../types/database/grid'
import CellField from './CellField.vue'
import GridCellText from './GridCellText.vue'
import GridHeading from './GridHeading.vue'

/** Rows and columns of values. Only the rows in sight are drawn. */
const props = withDefaults(
  defineProps<{
    label: string
    columns: readonly GridColumn[]
    rows: readonly GridRow[]
    picked: CellPlace | null
    canSort?: boolean
    /** Whether the user can type in a cell. */
    canType?: (place: CellPlace) => boolean
  }>(),
  { canSort: false, canType: () => false },
)
const emit = defineEmits<{
  pick: [place: CellPlace]
  sort: [column: string]
  write: [place: CellPlace, text: string]
  follow: [place: CellPlace]
  copy: [place: CellPlace]
}>()

/** The same height is in the style of the rows. */
const rowHeight = 29

const { t } = useI18n()
const frame = useTemplateRef<HTMLElement>('frame')
const { first, end, onScroll, scrollToRow } = useRowWindow(
  frame,
  () => props.rows.length,
  rowHeight,
)
const drawn = computed(() => props.rows.slice(first.value, end.value))
const widths = computed(() => gridWidths(props.columns, props.rows))

const typing = useGridTyping((place, text) => emit('write', place, text))
const cellAt = ({ row, column }: CellPlace) =>
  props.rows.find(({ key }) => key === row)?.cells[column]
/** Where the keys come in while no cell is picked. */
const firstPlace = computed(() => ({ row: props.rows[0]?.key ?? '', column: 0 }))
const isAt = (place: CellPlace | null | undefined, row: string, column: number) =>
  place?.row === row && place.column === column

function startTyping(place: CellPlace): void {
  if (props.canType(place)) typing.start(place, cellAt(place)?.text ?? '')
}

function onCellClick(row: string, column: number): void {
  if (isAt(typing.current.value?.place, row, column)) return
  if (isAt(props.picked, row, column)) startTyping({ row, column })
  else emit('pick', { row, column })
}

const onGridKey = useGridKeys({
  rows: () => props.rows.map(({ key }) => key),
  columnCount: () => props.columns.length,
  picked: () => props.picked ?? firstPlace.value,
  pick: (place) => emit('pick', place),
  type: startTyping,
  copy: (place) => emit('copy', place),
})

/** The keys go on from the picked cell, also after its text was typed. */
async function followPicked(): Promise<void> {
  if (!props.picked || typing.current.value) return
  const index = props.rows.findIndex(({ key }) => key === props.picked?.row)
  if (index < first.value || index >= end.value) scrollToRow(index)
  await nextTick()
  frame.value?.querySelector<HTMLElement>('td[tabindex="0"]')?.focus()
}
watch([() => props.picked, typing.current], followPicked)
</script>

<template>
  <div ref="frame" class="frame" @scroll.passive="onScroll">
    <!-- biome-ignore lint/a11y/noNoninteractiveElementToInteractiveRole: a table whose cells take keys is a grid -->
    <table role="grid" :aria-label="label" :aria-rowcount="rows.length + 1">
      <colgroup>
        <!-- 25px: the space beside the text, and the line. -->
        <col v-for="(width, index) in widths" :key="index" :style="{ width: `calc(${width}ch + 25px)` }" />
      </colgroup>
      <GridHeading :columns="columns" :can-sort="canSort" @sort="(name) => emit('sort', name)" />
      <tbody @keydown="onGridKey">
        <tr v-if="first" aria-hidden="true" :style="{ height: `${first * rowHeight}px` }" />
        <tr
          v-for="(row, index) in drawn"
          :key="row.key"
          class="values"
          :class="row.state"
          :aria-rowindex="first + index + 2"
        >
          <!-- biome-ignore lint/a11y/useKeyWithClickEvents: the body listens to the keys -->
          <td
            v-for="(cell, column) in row.cells"
            :key="column"
            :tabindex="isAt(picked ?? firstPlace, row.key, column) ? 0 : -1"
            :aria-selected="isAt(picked, row.key, column)"
            :class="{ number: columns[column]?.isNumber, note: cell.note, edited: cell.isEdited }"
            @click="onCellClick(row.key, column)"
          >
            <CellField
              v-if="isAt(typing.current.value?.place, row.key, column)"
              :label="t('database.grid.value', { name: columns[column]?.name })"
              :text="typing.current.value?.before ?? ''"
              @keep="typing.keep"
              @cancel="typing.cancel"
            />
            <GridCellText
              v-else
              :cell="cell"
              :leads="isAt(picked, row.key, column) && !!columns[column]?.isLink && !cell.note"
              @follow="emit('follow', { row: row.key, column })"
            />
          </td>
        </tr>
        <tr
          v-if="end < rows.length"
          aria-hidden="true"
          :style="{ height: `${(rows.length - end) * rowHeight}px` }"
        />
      </tbody>
    </table>
    <slot />
  </div>
</template>

<style scoped>
.frame {
  flex: 1 1 0;
  min-height: 0;
  /* A row that takes the focus does not hide under the heading. */
  scroll-padding-top: 34px;
  overflow: auto;
  outline: none;
}

table {
  width: max-content;
  min-width: 100%;
  table-layout: fixed;
  border-collapse: separate;
  border-spacing: 0;
  font: 12.5px / 20px var(--font-terminal);
  font-variant-ligatures: none;
}

td {
  position: relative;
  height: 29px;
  padding: 0;
  border-bottom: 1px solid color-mix(in srgb, var(--border) 45%, transparent);
  cursor: default;
}

.values:hover td {
  background: color-mix(in srgb, var(--surface-raised) 60%, transparent);
}

td.number {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

td.note {
  color: var(--text-muted);
  font-style: italic;
}

.values .edited {
  background: color-mix(in srgb, var(--you) 24%, transparent);
}

.values.added td {
  background: var(--diff-added);
}

.values.deleted td {
  background: var(--diff-removed);
  text-decoration: line-through;
}

.values td:focus-visible,
.values td[aria-selected="true"] {
  outline: 1.5px solid var(--you);
  outline-offset: -2px;
}
</style>

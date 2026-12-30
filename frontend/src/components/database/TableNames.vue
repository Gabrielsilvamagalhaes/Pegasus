<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { DatabaseLink } from '../../types/database/document'
import type { TableSummary } from '../../types/database/table'
import WindowIcon from '../icons/WindowIcon.vue'

/** The tables of one database that pass the filter. */
const props = defineProps<{ link: DatabaseLink; database: string; filter: string }>()
const emit = defineEmits<{ pick: [name: string] }>()

const { t, n } = useI18n()
const textOf = useFailureText()

const list = computed(() => props.link.lists[props.database])
const tables = computed(() => {
  const typed = props.filter.trim().toLowerCase()
  return (list.value?.tables ?? []).filter(({ name }) => name.toLowerCase().includes(typed))
})
const note = computed(() => {
  if (!list.value || tables.value.length) return ''
  if (list.value.failure) return textOf(list.value.failure)
  if (list.value.isLoading) return t('database.table.loading')
  return t(list.value.tables.length ? 'database.sidebar.noTable' : 'database.sidebar.noTables')
})
const shown = computed(() => {
  const open = props.link.documents.find(({ id }) => id === props.link.shownId)
  return open?.kind === 'table' && open.ref.database === props.database ? open.ref.name : ''
})
const countOf = ({ isView, rows }: TableSummary) => {
  if (isView) return t('database.sidebar.view')
  return rows < 0 ? '' : n(rows)
}
const titleOf = ({ name, isView, rows }: TableSummary) =>
  isView || rows < 0 ? name : `${name}\n${t('database.sidebar.rows', { count: n(rows) }, rows)}`
</script>

<template>
  <button
    v-for="table in tables"
    :key="table.name"
    type="button"
    class="quiet"
    name="open-table"
    :data-table="table.name"
    :aria-current="table.name === shown"
    :title="titleOf(table)"
    @click="emit('pick', table.name)"
  >
    <WindowIcon name="table" :size="15" />
    <span class="name">{{ table.name }}</span>
    <span class="count">{{ countOf(table) }}</span>
  </button>
  <p v-if="note" :class="{ failure: list?.failure }">{{ note }}</p>
</template>

<style scoped>
button {
  justify-content: flex-start;
  width: 100%;
  min-height: 30px;
  padding: 0 10px;
  font-weight: 400;
}

button[aria-current="true"] {
  background: var(--surface-selected);
}

svg,
.count {
  color: var(--text-muted);
}

.name {
  flex: 1;
  overflow: hidden;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.count {
  font: 11.5px var(--font-terminal);
}

p {
  padding: 6px 10px;
}

p:not(.failure) {
  color: var(--text-muted);
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { TableColumn, TableRef, TableShape } from '../../types/database/table'

/** What a table is made of. It is only to be read. */
const props = defineProps<{ shape: TableShape; tableRef: TableRef }>()

const { t } = useI18n()

/** Names the database only for a table of another one. */
function targetOf({ table, column }: NonNullable<TableColumn['pointsTo']>): string {
  const isNear = table.database === props.tableRef.database
  const name = isNear ? table.name : `${table.database}.${table.name}`
  return t('database.structure.pointsTo', { table: name, column })
}

function aboutOf(column: TableColumn): string {
  const { isPrimary, countsUp, isGenerated, pointsTo, comment } = column
  const facts = [
    isPrimary && t(`database.structure.${countsUp ? 'primaryCounting' : 'primary'}`),
    !isPrimary && countsUp && t('database.structure.counting'),
    isGenerated && t('database.structure.generated'),
    pointsTo && targetOf(pointsTo),
    comment,
  ]
  return facts.filter(Boolean).join('. ')
}
const defaultOf = (column: TableColumn) => (column.hasDefault ? column.default : '')
</script>

<template>
  <div class="structure">
    <section>
      <h2>{{ t('database.structure.columns') }}</h2>
      <table>
        <thead>
          <tr>
            <th scope="col" style="width: 17%">{{ t('database.structure.name') }}</th>
            <th scope="col" style="width: 31%">{{ t('database.structure.type') }}</th>
            <th scope="col" style="width: 8%">{{ t('database.structure.nullable') }}</th>
            <th scope="col" style="width: 20%">{{ t('database.structure.default') }}</th>
            <th scope="col" style="width: 24%">{{ t('database.structure.about') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="column in shape.columns" :key="column.name">
            <th scope="row">{{ column.name }}</th>
            <td class="code">{{ column.type }}</td>
            <td>{{ t(`database.structure.${column.isNullable ? 'yes' : 'no'}`) }}</td>
            <td class="code">{{ defaultOf(column) }}</td>
            <td>{{ aboutOf(column) }}</td>
          </tr>
        </tbody>
      </table>
    </section>
    <section>
      <h2>{{ t('database.structure.indexes') }}</h2>
      <p v-if="!shape.indexes.length">{{ t('database.structure.noIndex') }}</p>
      <table v-else>
        <thead>
          <tr>
            <th scope="col" style="width: 30%">{{ t('database.structure.name') }}</th>
            <th scope="col" style="width: 40%">{{ t('database.structure.indexColumns') }}</th>
            <th scope="col" style="width: 30%">{{ t('database.structure.values') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="index in shape.indexes" :key="index.name">
            <th scope="row">{{ index.name }}</th>
            <td class="code">{{ index.columns.join(', ') }}</td>
            <td>{{ t(`database.structure.${index.isUnique ? 'unique' : 'notUnique'}`) }}</td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>

<style scoped>
.structure {
  display: grid;
  flex: 1 1 0;
  gap: 28px;
  align-content: start;
  min-height: 0;
  padding: 16px 20px 24px;
  overflow: auto;
}

section {
  min-width: 620px;
  max-width: 1000px;
}

table {
  width: 100%;
  margin-top: 4px;
  border-collapse: separate;
  border-spacing: 0;
  table-layout: fixed;
}

th,
td {
  padding: 8px 16px 8px 0;
  border-bottom: 1px solid color-mix(in srgb, var(--border) 60%, transparent);
  overflow-wrap: anywhere;
  text-align: left;
  vertical-align: top;
}

thead th {
  color: var(--text-muted);
  font-weight: 600;
}

tbody th,
.code {
  font: 400 12.5px / 1.5 var(--font-terminal);
  font-variant-ligatures: none;
}

tbody th {
  font-weight: 600;
}

p {
  color: var(--text-muted);
}
</style>

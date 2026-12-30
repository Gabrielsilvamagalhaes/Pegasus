<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { GridColumn } from '../../types/database/grid'

/** The names of the columns, over the rows that scroll under them. */
defineProps<{ columns: readonly GridColumn[]; canSort: boolean }>()
const emit = defineEmits<{ sort: [column: string] }>()

const { t } = useI18n()
const signs = { none: '', ascending: '↑', descending: '↓' } as const
</script>

<template>
  <thead>
    <tr>
      <th
        v-for="(column, index) in columns"
        :key="index"
        scope="col"
        class="grid-heading"
        :class="{ number: column.isNumber }"
        :aria-sort="canSort ? column.order : undefined"
      >
        <button
          v-if="canSort"
          type="button"
          class="heading quiet"
          name="sort-rows"
          :data-column="column.name"
          :title="t('database.grid.sort', { name: column.name })"
          @click="emit('sort', column.name)"
        >
          <span class="name">{{ column.name }}</span>
          <small>{{ column.type }}</small>
          <span class="sign" aria-hidden="true">{{ signs[column.order] }}</span>
        </button>
        <span v-else class="heading" :title="column.name">
          <span class="name">{{ column.name }}</span>
          <small v-if="column.type">{{ column.type }}</small>
        </span>
      </th>
    </tr>
  </thead>
</template>

<style scoped>
th {
  position: sticky;
  z-index: 2;
  top: 0;
  height: 33px;
  padding: 0;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
  font-weight: 400;
  text-align: left;
}

.heading {
  display: flex;
  gap: 7px;
  align-items: baseline;
  justify-content: flex-start;
  width: 100%;
  min-height: 32px;
  padding: 0 12px;
  border-radius: 0;
  font: 600 12.5px / 32px var(--font-terminal);
  font-variant-ligatures: none;
  white-space: nowrap;
}

.number .heading {
  justify-content: flex-end;
}

.heading:focus-visible {
  outline-offset: -2px;
}

.name {
  overflow: hidden;
  text-overflow: ellipsis;
}

small {
  color: var(--text-muted);
  font-weight: 400;
  font-size: 11.5px;
}

.sign {
  flex: none;
  color: var(--you);
}

.sign:empty {
  display: none;
}
</style>

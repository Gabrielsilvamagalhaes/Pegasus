<script setup lang="ts">
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseDocuments } from '../../composables/database/useDatabaseDocuments'
import { useDatabaseLinks } from '../../composables/database/useDatabaseLinks'
import type { DatabaseService } from '../../services/database/databaseService'
import { queryBookServiceKey } from '../../services/database/queryBookService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { databaseViewId } from '../../stores/tabs/useViewTabStore'
import type { DatabaseLink } from '../../types/database/document'
import WindowIcon from '../icons/WindowIcon.vue'
import SavedQueryList from './SavedQueryList.vue'
import TableNames from './TableNames.vue'

/** The saved queries of a connection, and its databases with their tables. */
const props = defineProps<{ link: DatabaseLink; service: DatabaseService }>()

const { t } = useI18n()
const tabs = useTabStore()
const links = useDatabaseLinks(props.service)
const documents = useDatabaseDocuments(props.service)
// Optional, as the databases are in DatabaseSection.vue.
const book = inject(queryBookServiceKey, null)
const filter = ref('')

const isAlone = computed(() => props.link.databases.length === 1)
const isExpanded = (database: string) => props.link.expanded.includes(database)

function onTablePick(database: string, name: string): void {
  documents.showTable(props.link, { database, name })
  tabs.showView(databaseViewId(props.link.id))
}
</script>

<template>
  <div class="tree">
    <SavedQueryList v-if="book" :link="link" :service="service" :book="book" />
    <input
      v-if="link.databases.length && !isAlone && link.expanded.length"
      v-model="filter"
      name="filter-tables"
      spellcheck="false"
      :aria-label="t('database.sidebar.filter')"
      :placeholder="t('database.sidebar.filter')"
    />
    <section v-for="database in link.databases" :key="database" :data-database="database">
      <div class="database">
        <h3 v-if="isAlone && isExpanded(database)">{{ database }}</h3>
        <button
          v-else
          type="button"
          class="quiet"
          name="toggle-database"
          :aria-expanded="isExpanded(database)"
          @click="links.toggleDatabase(link, database)"
        >
          <WindowIcon :name="isExpanded(database) ? 'chevronDown' : 'chevronRight'" :size="14" />
          <span>{{ database }}</span>
        </button>
        <span v-if="isAlone" class="kind">{{ t('database.sidebar.database') }}</span>
        <button
          v-if="isExpanded(database)"
          type="button"
          class="icon"
          name="reload-tables"
          :aria-label="t('database.sidebar.reload', { name: database })"
          :title="t('database.sidebar.reload', { name: database })"
          @click="links.loadTables(link, database)"
        >
          <WindowIcon name="refresh" :size="14" />
        </button>
      </div>
      <input
        v-if="isAlone"
        v-model="filter"
        name="filter-tables"
        spellcheck="false"
        :aria-label="t('database.sidebar.filter')"
        :placeholder="t('database.sidebar.filter')"
      />
      <TableNames
        v-if="isExpanded(database)"
        :link="link"
        :database="database"
        :filter="filter"
        @pick="(name) => onTablePick(database, name)"
      />
    </section>
  </div>
</template>

<style scoped>
.tree,
section {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1px;
}

.tree {
  padding: 0 0 6px 14px;
}

.database {
  display: flex;
  gap: 4px;
  align-items: center;
  min-height: 30px;
  padding-right: 4px;
}

h3 {
  flex: 1;
  margin: 0;
  padding-left: 10px;
  overflow: hidden;
  font: inherit;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kind {
  color: var(--text-muted);
  font-size: 12px;
}

[name="toggle-database"] {
  flex: 1;
  justify-content: flex-start;
  min-width: 0;
  min-height: 30px;
  padding: 0 6px;
}

[name="toggle-database"] span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.icon {
  width: 24px;
  min-height: 24px;
}

input {
  width: auto;
  min-height: 30px;
  margin: 0 2px 4px 8px;
}
</style>

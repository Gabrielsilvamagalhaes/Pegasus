<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import DatabaseFooter from '../../components/database/DatabaseFooter.vue'
import DocumentTabs from '../../components/database/DocumentTabs.vue'
import LinkStateCard from '../../components/database/LinkStateCard.vue'
import NoDocumentNote from '../../components/database/NoDocumentNote.vue'
import QueryPane from '../../components/database/QueryPane.vue'
import TablePane from '../../components/database/TablePane.vue'
import { useDatabaseDocuments } from '../../composables/database/useDatabaseDocuments'
import { useDatabaseLeaving } from '../../composables/database/useDatabaseLeaving'
import { useDatabaseLinks } from '../../composables/database/useDatabaseLinks'
import { useTableRows } from '../../composables/database/useTableRows'
import type { DatabaseService } from '../../services/database/databaseService'
import { changeCount } from '../../services/database/tableEdits'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import type { DatabaseConnection } from '../../types/database/connection'
import type { DatabaseLink } from '../../types/database/document'

/** A connection to a database: its open tables and queries, and how it is doing. */
const props = defineProps<{
  service: DatabaseService
  link: DatabaseLink
  connection: DatabaseConnection
}>()

const store = useDatabaseStore()
const links = useDatabaseLinks(props.service)
const documents = useDatabaseDocuments(props.service)
const leaving = useDatabaseLeaving(props.service)
const rows = useTableRows(props.service)
const tablePanes = useTemplateRef<InstanceType<typeof TablePane>[]>('tablePanes')

const shown = computed(
  () => props.link.documents.find(({ id }) => id === props.link.shownId) ?? null,
)
const isOpen = computed(() => props.link.state === 'open')

/** The first table with changes shows them: they cannot be applied to a read-only one. */
function onReadOnlyChange(isReadOnly: boolean): void {
  const waiting = props.link.documents.find(
    (open) => open.kind === 'table' && changeCount(open.edits) > 0,
  )
  if (!isReadOnly || !waiting) {
    void links.setReadOnly(props.link, isReadOnly)
    return
  }
  Object.assign(props.link, { shownId: waiting.id })
  const pane = tablePanes.value?.find(({ $props }) => $props.table === waiting)
  void pane?.review()
}

function onPageTurn(offset: number): void {
  if (shown.value?.kind === 'table') void rows.turnTo(props.link, shown.value, offset)
}
</script>

<template>
  <section class="database" :aria-label="connection.name">
    <DocumentTabs
      v-if="isOpen || link.documents.length"
      :link="link"
      :can-add="isOpen"
      @show="(id) => (link.shownId = id)"
      @close="(open) => leaving.closeDocument(link, open)"
      @add="documents.addQuery(link)"
    />
    <LinkStateCard
      v-if="!isOpen"
      :link="link"
      :connection="connection"
      @connect="(password, remembers) => links.connect(connection.id, password, remembers)"
      @cancel="links.cancel(link)"
      @edit="store.editing = { connection }"
    />
    <template v-for="open in link.documents" :key="open.id">
      <TablePane
        v-if="open.kind === 'table'"
        v-show="open === shown"
        ref="tablePanes"
        :link="link"
        :table="open"
        :connection="connection"
        :service="service"
      />
      <QueryPane
        v-else
        v-show="open === shown"
        :link="link"
        :query="open"
        :connection="connection"
        :service="service"
      />
    </template>
    <NoDocumentNote
      v-if="isOpen && !shown"
      :user="connection.user"
      :has-databases="link.databases.length > 0"
      @query="documents.addQuery(link)"
      @edit="store.editing = { connection }"
    />
    <DatabaseFooter
      v-if="isOpen || link.documents.length"
      :link="link"
      :connection="connection"
      :document="shown"
      @turn="onPageTurn"
      @read-only="onReadOnlyChange"
    />
  </section>
</template>

<style scoped>
.database {
  display: flex;
  flex-direction: column;
  height: 100%;
}
</style>

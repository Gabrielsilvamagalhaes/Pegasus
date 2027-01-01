<script setup lang="ts">
import { computed, onMounted, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseDocuments } from '../../composables/database/useDatabaseDocuments'
import { useQueryHistory } from '../../composables/database/useQueryHistory'
import { useSqlPaint } from '../../composables/database/useSqlPaint'
import { useFailureText } from '../../composables/useFailureText'
import type { DatabaseService } from '../../services/database/databaseService'
import { type HistoryDay, historyDays, runsWith } from '../../services/database/historyDays'
import type { QueryBookService } from '../../services/database/queryBookService'
import { shownRuns, useQueryBookStore } from '../../stores/database/useQueryBookStore'
import type { DatabaseConnection } from '../../types/database/connection'
import type { DatabaseLink } from '../../types/database/document'
import type { RememberedRun } from '../../types/database/queryBook'
import WindowIcon from '../icons/WindowIcon.vue'
import HistoryEntry from './HistoryEntry.vue'

/** What ran in a connection, beside the query in front. */
const props = defineProps<{
  link: DatabaseLink
  connection: DatabaseConnection
  service: DatabaseService
  book: QueryBookService
}>()

const { t, n } = useI18n()
const textOf = useFailureText()
const store = useQueryBookStore()
const documents = useDatabaseDocuments(props.service)
const history = useQueryHistory(props.book)
const paint = useSqlPaint()
const panel = useTemplateRef<HTMLElement>('panel')
const entries = useTemplateRef<HTMLElement>('entries')
// The panel is another one in every tab, and the user stays where they are in it.
const { sight } = store

const list = computed(() => store.history[props.link.id])
const found = computed(() => runsWith(list.value?.items ?? [], sight.search))
const days = computed(() => historyDays(found.value.slice(0, sight.limit), Date.now()))
const namesDatabase = computed(() => props.link.databases.length > 1)
const note = computed(() => {
  if (!list.value || found.value.length) return ''
  return t(list.value.items.length ? 'querybook.history.noMatch' : 'querybook.history.empty')
})
const nameOf = ({ kind, start }: HistoryDay) =>
  kind === 'earlier'
    ? new Date(start).toLocaleDateString(undefined, { dateStyle: 'long' })
    : t(`querybook.history.${kind}`)

function onPick({ text, database }: RememberedRun): void {
  documents.openQuery(props.link, { text, database, savedId: null })
  // In a narrow window it lies over the query that was just opened.
  const isOver = panel.value && getComputedStyle(panel.value).position === 'absolute'
  if (isOver) store.toggleHistory()
}

function onSave({ text, database }: RememberedRun): void {
  const details = { name: '', text, database, inAll: false }
  store.question = { kind: 'save', link: props.link, id: null, details, query: null }
}

function onScroll(): void {
  sight.top = entries.value?.scrollTop ?? 0
}

const load = () => history.load(props.link.id)
const running = computed(
  () => props.link.documents.filter((open) => open.kind === 'query' && open.isRunning).length,
)
watch(running, (now, before) => {
  if (now < before) void load()
})
onMounted(() => {
  if (entries.value) entries.value.scrollTop = sight.top
  void load()
})
</script>

<template>
  <aside ref="panel" class="query-history" :aria-label="t('querybook.history.title', { connection: connection.name })">
    <div class="search">
      <input
        v-model="sight.search"
        name="search-history"
        spellcheck="false"
        :aria-label="t('querybook.history.search')"
        :placeholder="t('querybook.history.search')"
      />
      <button
        type="button"
        class="icon"
        name="close-history"
        :aria-label="t('querybook.history.close')"
        :title="t('querybook.history.close')"
        @click="store.toggleHistory()"
      >
        <WindowIcon name="close" :size="15" />
      </button>
    </div>
    <div ref="entries" class="entries" @scroll.passive="onScroll">
      <p v-if="list?.failure" class="failure" role="alert">{{ textOf(list.failure) }}</p>
      <section v-for="day in days" :key="day.start">
        <h3>{{ nameOf(day) }}</h3>
        <HistoryEntry
          v-for="run in day.runs"
          :key="run.id"
          :run="run"
          :paint="paint"
          :names-database="namesDatabase"
          @pick="onPick(run)"
          @save="onSave(run)"
          @remove="history.remove(link.id, run)"
        />
      </section>
      <button
        v-if="found.length > sight.limit"
        type="button"
        class="small more"
        name="more-history"
        @click="sight.limit += shownRuns"
      >
        {{ t('querybook.history.more', { count: n(Math.min(shownRuns, found.length - sight.limit)) }) }}
      </button>
      <p v-if="note">{{ note }}</p>
    </div>
    <div class="about">
      <p>{{ t('querybook.history.about') }}</p>
      <button
        v-if="list?.items.length"
        type="button"
        name="forget-history"
        @click="store.question = { kind: 'forget', link }"
      >
        {{ t('querybook.history.forget') }}
      </button>
    </div>
  </aside>
</template>

<style scoped>
aside {
  display: flex;
  flex: none;
  flex-direction: column;
  width: 330px;
  min-height: 0;
  border-left: 1px solid var(--border);
  background: var(--surface);
}

.search {
  display: flex;
  flex: none;
  gap: 8px;
  align-items: center;
  padding: 8px 8px 8px 12px;
}

.search input {
  flex: 1;
  min-height: 32px;
}

.search .icon {
  width: 28px;
  min-height: 28px;
}

.entries {
  flex: 1 1 0;
  min-height: 0;
  padding: 0 6px 8px;
  overflow: auto;
}

h3 {
  margin: 0;
  padding: 8px 8px 4px;
  color: var(--text-muted);
  font: 600 12px / 1.4 var(--font-ui);
}

.entries p {
  padding: 8px;
}

p:not(.failure) {
  color: var(--text-muted);
}

.more {
  margin: 8px;
}

.about {
  display: grid;
  flex: none;
  gap: 8px;
  justify-items: start;
  padding: 10px 12px 12px;
  border-top: 1px solid var(--border);
  font-size: 12px;
}

.about button {
  min-height: 32px;
  padding: 0 12px;
}

@container query-desk (max-width: 760px) {
  aside {
    position: absolute;
    z-index: 5;
    inset: 0;
    width: auto;
    border-left: 0;
  }
}
</style>

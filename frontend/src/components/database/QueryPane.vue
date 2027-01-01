<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseLinks } from '../../composables/database/useDatabaseLinks'
import { useQueryOutput } from '../../composables/database/useQueryOutput'
import { useQueryRuns } from '../../composables/database/useQueryRuns'
import { useQuerySaving } from '../../composables/database/useQuerySaving'
import type { DatabaseService } from '../../services/database/databaseService'
import { queryBookServiceKey } from '../../services/database/queryBookService'
import { injectRequired } from '../../services/injectRequired'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import type { DatabaseConnection } from '../../types/database/connection'
import type { DatabaseLink, QueryDocument } from '../../types/database/document'
import WindowIcon from '../icons/WindowIcon.vue'
import EveryRowDialog from './EveryRowDialog.vue'
import FailureCard from './FailureCard.vue'
import QueryHistoryPanel from './QueryHistoryPanel.vue'
import QueryResultRows from './QueryResultRows.vue'
import SavedQueryButtons from './SavedQueryButtons.vue'
import SaveRowsMenu from './SaveRowsMenu.vue'
import SqlText from './SqlText.vue'

/** An open query with its result under it, and the history beside them. */
const props = defineProps<{
  link: DatabaseLink
  query: QueryDocument
  connection: DatabaseConnection
  service: DatabaseService
}>()

const { t } = useI18n()
const { service, link, query } = props
const runs = useQueryRuns(service, useDatabaseLinks(service))
const output = useQueryOutput(service, link, query)
const book = injectRequired(queryBookServiceKey)
const store = useQueryBookStore()
const saving = useQuerySaving(book, service, link, query)
const editor = useTemplateRef<InstanceType<typeof SqlText>>('editor')

const isOpen = computed(() => link.state === 'open')
const canSave = computed(
  () => isOpen.value && !query.isRunning && !!query.result?.canRepeat && !!query.result.columns.length,
)
const hint = computed(() => {
  const key = saving.keeping.value === 'new' ? 'database.query.hint' : 'querybook.bar.hint'
  return t(key, { keys: 'Ctrl+Enter' })
})

function onRun(text: string): void {
  if (isOpen.value) void runs.run(link, query, text)
}
</script>

<template>
  <div class="pane">
    <div class="bar">
      <button v-if="query.isRunning" type="button" class="danger" name="stop-query" @click="runs.stop(link, query)">
        <WindowIcon name="stopBox" :size="15" />
        {{ t('database.query.stop') }}
      </button>
      <button
        v-else
        type="button"
        class="primary"
        name="run-query"
        :disabled="!isOpen || !query.text.trim()"
        @click="editor?.run()"
      >
        <WindowIcon name="play" :size="14" />
        {{ t('database.query.run') }}
      </button>
      <SavedQueryButtons :saving="saving" />
      <span class="hint"><span>{{ hint }}</span></span>
      <button
        type="button"
        class="history"
        name="toggle-history"
        :aria-pressed="store.isHistoryShown"
        @click="store.toggleHistory()"
      >
        <WindowIcon name="history" :size="15" />
        {{ t('querybook.bar.history') }}
      </button>
      <SaveRowsMenu
        name="save-result"
        :text="t('database.saving.saveAs')"
        :disabled="!canSave"
        @save="output.saveResult"
      />
    </div>
    <div class="desk">
      <div class="work">
        <SqlText ref="editor" v-model="query.text" class="text" :label="t('database.query.text')" @run="onRun" @save="saving.saveByKey()" />
        <div class="result">
          <p v-if="query.isRunning" class="note" role="status">{{ t('database.query.running') }}</p>
          <p v-else-if="query.failure?.code === 'database.stopped'" class="note" role="status">
            {{ t('database.query.stopped') }}
          </p>
          <FailureCard v-else-if="query.failure" :failure="query.failure" :connection="connection" />
          <QueryResultRows
            v-else-if="query.result"
            :key="query.ran"
            :result="query.result"
            :can-read="canSave"
            @more="runs.loadMore(link, query)"
            @save="output.saveResult"
            @copy="output.copyText"
          />
          <p v-else class="note">{{ t('database.query.nothing') }}</p>
        </div>
      </div>
      <QueryHistoryPanel
        v-if="store.isHistoryShown && link.shownId === query.id"
        :link="link"
        :connection="connection"
        :service="service"
        :book="book"
      />
    </div>
    <EveryRowDialog
      :question="query.question"
      @confirm="runs.confirm(link, query)"
      @dismiss="query.question = null"
    />
  </div>
</template>

<style scoped>
.pane,
.work,
.result {
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  min-height: 0;
}

.work {
  min-width: 0;
}

/* The container is not the whole pane, as the menu of the bar is fixed to the window. */
.desk {
  position: relative;
  display: flex;
  flex: 1 1 0;
  min-height: 0;
  container: query-desk / inline-size;
}

.history[aria-pressed="true"] {
  background: var(--surface-selected);
}

.bar {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
}

.bar button {
  min-height: 32px;
  padding: 0 12px;
}

.hint {
  display: flex;
  flex: 1 1 0;
  flex-wrap: wrap;
  min-width: 0;
  height: 1.45em;
  overflow: hidden;
  color: var(--text-muted);
  white-space: nowrap;
}

/* A text that does not fit beside this goes to a second line, which is not seen. */
.hint::before {
  width: 1px;
  height: 100%;
  content: "";
}

.text {
  flex: none;
  height: clamp(110px, 30%, 320px);
}

.result {
  border-top: 1px solid var(--border);
}

.note {
  padding: 16px 14px;
  color: var(--text-muted);
}

/* The history lies over it there, and lets it through in a theme of glass. */
@container query-desk (max-width: 760px) {
  .work:has(+ aside) {
    visibility: hidden;
  }
}
</style>

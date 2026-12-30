<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseLinks } from '../../composables/database/useDatabaseLinks'
import { useQueryOutput } from '../../composables/database/useQueryOutput'
import { useQueryRuns } from '../../composables/database/useQueryRuns'
import type { DatabaseService } from '../../services/database/databaseService'
import type { DatabaseConnection } from '../../types/database/connection'
import type { DatabaseLink, QueryDocument } from '../../types/database/document'
import WindowIcon from '../icons/WindowIcon.vue'
import EveryRowDialog from './EveryRowDialog.vue'
import FailureCard from './FailureCard.vue'
import QueryResultRows from './QueryResultRows.vue'
import SaveRowsMenu from './SaveRowsMenu.vue'
import SqlText from './SqlText.vue'

/** An open query with its result under it. */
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
const editor = useTemplateRef<InstanceType<typeof SqlText>>('editor')

const isOpen = computed(() => link.state === 'open')
const canSave = computed(
  () => isOpen.value && !query.isRunning && !!query.result?.canRepeat && !!query.result.columns.length,
)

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
      <span class="hint">{{ t('database.query.hint', { keys: 'Ctrl+Enter' }) }}</span>
      <SaveRowsMenu
        name="save-result"
        :text="t('database.saving.saveAs')"
        :disabled="!canSave"
        @save="output.saveResult"
      />
    </div>
    <SqlText ref="editor" v-model="query.text" class="text" :label="t('database.query.text')" @run="onRun" />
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
    <EveryRowDialog
      :question="query.question"
      @confirm="runs.confirm(link, query)"
      @dismiss="query.question = null"
    />
  </div>
</template>

<style scoped>
.pane,
.result {
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  min-height: 0;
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
  flex: 1 1 0;
  min-width: 0;
  overflow: hidden;
  color: var(--text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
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
</style>

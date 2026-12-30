<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TableChanges } from '../../composables/database/useTableChanges'
import type { DatabaseConnection } from '../../types/database/connection'
import WindowDialog from '../window/WindowDialog.vue'
import FailureCard from './FailureCard.vue'
import SqlText from './SqlText.vue'

/** Shows the changes of a table as SQL before they run, and why they did not. */
const props = defineProps<{
  changes: TableChanges
  count: number
  connection: DatabaseConnection
  /** Where the database is, in words. */
  place: string
  hasTransactions: boolean
}>()

const { t } = useI18n()
const { isReviewing, script, failure, isApplying } = props.changes
const isOpen = computed({
  get: () => isReviewing.value,
  // While they are being applied, there is an answer to wait for.
  set: (open) => {
    if (open || !isApplying.value) isReviewing.value = open
  },
})
const isStale = computed(() =>
  ['database.row_changed', 'database.unknown_outcome'].includes(failure.value?.code ?? ''),
)
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="t('database.changes.title')">
    <FailureCard v-if="failure" class="reason" :failure="failure" :connection="connection" is-applying />
    <template v-else>
      <p>{{ t(hasTransactions ? 'database.changes.text' : 'database.changes.noTransactions', { place }) }}</p>
      <SqlText
        v-if="isReviewing"
        class="script"
        :model-value="script"
        read-only
        :label="t('database.changes.script')"
      />
    </template>
    <div class="actions">
      <button type="button" name="keep-editing" :disabled="isApplying" @click="isOpen = false">
        {{ t('database.changes.keep') }}
      </button>
      <button
        v-if="isStale"
        type="button"
        class="primary"
        name="load-again"
        @click="changes.loadAgain()"
      >
        {{ t('database.changes.again') }}
      </button>
      <button
        v-else-if="!failure"
        type="button"
        class="primary"
        name="apply-changes"
        :disabled="isApplying || !script"
        @click="changes.apply()"
      >
        {{ isApplying ? t('database.changes.applying') : t('database.changes.apply', count) }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.reason {
  padding: 0;
}

.script {
  display: flex;
  flex-direction: column;
  max-height: 300px;
  overflow: auto;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
}
</style>

<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseLeaving } from '../../composables/database/useDatabaseLeaving'
import { databaseServiceKey } from '../../services/database/databaseService'
import { changeCount } from '../../services/database/tableEdits'
import { useDatabaseStore, waitingChanges } from '../../stores/database/useDatabaseStore'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks before changes that were not applied are lost with their table or connection. */
const service = inject(databaseServiceKey, null)
const { t } = useI18n()
const store = useDatabaseStore()
const book = useQueryBookStore()
const leaving = service && useDatabaseLeaving(service)

const isOpen = computed({
  get: () => store.leaving !== null,
  set: (open) => {
    if (!open) store.leaving = null
  },
})
const title = computed(() => {
  if (!store.leaving) return ''
  const { link, document } = store.leaving
  if (document) return t('database.leaving.table', { name: document.ref.name })
  return t('database.leaving.connection', { name: store.find(link.id)?.name })
})
const count = computed(() => {
  if (!store.leaving) return 0
  const { link, document } = store.leaving
  return document ? changeCount(document.edits) : waitingChanges(link)
})
/** Saved queries with changes, which only the connection takes with it. */
const edited = computed(() =>
  store.leaving && !store.leaving.document ? book.editedCount(store.leaving.link) : 0,
)
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="title">
    <p v-if="count">{{ t('database.leaving.text', count) }}</p>
    <p v-if="edited">{{ t('querybook.leaving.connection', edited) }}</p>
    <div class="actions">
      <button type="button" name="keep-changes" @click="isOpen = false">
        {{ t('database.leaving.keep') }}
      </button>
      <button type="button" class="danger" name="lose-changes" @click="leaving?.confirm()">
        {{ t('database.leaving.discard') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseDocuments } from '../../composables/database/useDatabaseDocuments'
import { useQueryHistory } from '../../composables/database/useQueryHistory'
import { useQuestionAnswer } from '../../composables/database/useQuestionAnswer'
import type { SavedQueryActions } from '../../composables/database/useSavedQueries'
import type { DatabaseService } from '../../services/database/databaseService'
import type { QueryBookService } from '../../services/database/queryBookService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks before a saved query, a change to one or the history is lost. */
const props = defineProps<{
  saved: SavedQueryActions
  service: DatabaseService
  book: QueryBookService
}>()

const { t } = useI18n()
const databases = useDatabaseStore()
const store = useQueryBookStore()
const documents = useDatabaseDocuments(props.service)
const history = useQueryHistory(props.book)
const { isBusy, failure, answer } = useQuestionAnswer()

const asked = computed(() => (store.question?.kind === 'save' ? null : store.question))
const isOpen = computed({
  get: () => asked.value !== null,
  set: (open) => {
    if (!open && asked.value) store.question = null
  },
})
const words = computed(() => {
  const question = asked.value
  if (question?.kind === 'delete') {
    const title = t('querybook.deleting.title', { name: question.saved.name })
    return { title, text: t('querybook.deleting.text'), keep: t('querybook.deleting.keep') }
  }
  if (question?.kind === 'forget') {
    const connection = databases.find(question.link.id)?.name
    const title = t('querybook.history.forgetTitle', { connection })
    return { title, text: t('querybook.history.forgetText'), keep: t('querybook.history.keep') }
  }
  const name = question && store.savedOf(question.link.id, question.query)?.name
  const title = t('querybook.leaving.title', { name })
  return { title, text: t('querybook.leaving.text'), keep: t('querybook.leaving.keep') }
})
const lose = computed(() => {
  if (asked.value?.kind === 'delete') return t('querybook.deleting.confirm')
  return t(asked.value?.kind === 'forget' ? 'querybook.history.forget' : 'querybook.leaving.discard')
})

function onLoseClick(): void {
  const question = asked.value
  if (!question) return
  void answer(async () => {
    if (question.kind === 'delete') await props.saved.remove(question.link, question.saved)
    else if (question.kind === 'forget') await history.forget(question.link.id)
    else documents.close(question.link, question.query)
  })
}

function onSaveClick(): void {
  const question = asked.value
  if (question?.kind !== 'leave') return
  void answer(async () => {
    await props.saved.saveChanges(question.link, question.query)
    documents.close(question.link, question.query)
  })
}
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="words.title">
    <p>{{ words.text }}</p>
    <p v-if="failure" class="failure" role="alert">{{ failure }}</p>
    <div class="actions">
      <button type="button" name="keep-queries" @click="isOpen = false">{{ words.keep }}</button>
      <button
        type="button"
        name="lose-queries"
        :class="{ danger: asked?.kind !== 'leave' }"
        :disabled="isBusy"
        @click="onLoseClick"
      >
        {{ lose }}
      </button>
      <button
        v-if="asked?.kind === 'leave'"
        type="button"
        class="primary"
        name="save-and-close"
        :disabled="isBusy"
        @click="onSaveClick"
      >
        {{ t('querybook.leaving.save') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
}
</style>

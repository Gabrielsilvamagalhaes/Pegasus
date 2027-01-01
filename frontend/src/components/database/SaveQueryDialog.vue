<script setup lang="ts">
import { computed, nextTick, reactive, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useQuestionAnswer } from '../../composables/database/useQuestionAnswer'
import type { SavedQueryActions } from '../../composables/database/useSavedQueries'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import WindowDialog from '../window/WindowDialog.vue'
import SqlText from './SqlText.vue'

/** Gives a query a name, or a saved one another name or place. */
const props = defineProps<{ saved: SavedQueryActions }>()

const { t } = useI18n()
const databases = useDatabaseStore()
const store = useQueryBookStore()
const { isBusy, failure, answer } = useQuestionAnswer()
const nameField = useTemplateRef<HTMLInputElement>('nameField')
const fields = reactive({ name: '', inAll: false })

const asked = computed(() => (store.question?.kind === 'save' ? store.question : null))
const isOpen = computed({
  get: () => asked.value !== null,
  set: (open) => {
    if (!open && asked.value) store.question = null
  },
})
const connection = computed(() => databases.find(asked.value?.link.id ?? '')?.name ?? '')
const isTaken = computed(() => {
  const name = fields.name.trim().toLowerCase()
  const known = store.saved[asked.value?.link.id ?? '']?.items ?? []
  return known.some((other) => other.id !== asked.value?.id && other.name.toLowerCase() === name)
})
const problem = computed(() => (isTaken.value ? t('querybook.errors.name_taken') : failure.value))

watch(asked, async (question) => {
  if (!question) return
  Object.assign(fields, { name: question.details.name, inAll: question.details.inAll })
  // The dialog opens first, and puts the focus on its close button.
  await nextTick()
  nameField.value?.focus()
})

function onSubmit(): void {
  const question = asked.value
  if (!question || !fields.name.trim() || isTaken.value) return
  void answer(async () => {
    const { link, id, details, query } = question
    const savedId = await props.saved.save(link, id, { ...details, ...fields })
    if (query) query.savedId = savedId
  })
}
</script>

<template>
  <WindowDialog
    v-model:open="isOpen"
    :title="t(asked?.id ? 'querybook.form.editTitle' : 'querybook.form.title')"
  >
    <form novalidate @submit.prevent="onSubmit">
      <label class="name">
        <span>{{ t('querybook.form.name') }}</span>
        <input
          ref="nameField"
          v-model="fields.name"
          name="saved-query-name"
          autocomplete="off"
          spellcheck="false"
          :placeholder="t('querybook.form.namePlaceholder')"
        />
      </label>
      <p v-if="problem" class="failure" role="alert">{{ problem }}</p>
      <SqlText
        v-if="asked"
        class="script"
        :model-value="asked.details.text"
        read-only
        :label="t('querybook.form.text')"
      />
      <fieldset>
        <legend>{{ t('querybook.form.where') }}</legend>
        <label>
          <input v-model="fields.inAll" type="radio" name="saved-query-place" :value="false" />
          <span>{{ t('querybook.form.here', { connection }) }}</span>
        </label>
        <label>
          <input v-model="fields.inAll" type="radio" name="saved-query-place" :value="true" />
          <span>
            {{ t('querybook.form.all') }}
            <span class="hint">{{ t('querybook.form.allHint') }}</span>
          </span>
        </label>
      </fieldset>
      <div class="actions">
        <button type="button" name="cancel-save-query" @click="isOpen = false">
          {{ t('querybook.form.cancel') }}
        </button>
        <button
          type="submit"
          class="primary"
          name="confirm-save-query"
          :disabled="!fields.name.trim() || isTaken || isBusy"
        >
          {{ t(asked?.id ? 'querybook.form.saveEdit' : 'querybook.form.save') }}
        </button>
      </div>
    </form>
  </WindowDialog>
</template>

<style scoped>
form,
.name,
fieldset {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
}

form {
  gap: 14px;
}

.name {
  gap: 6px;
}

.name > span,
legend {
  font-weight: 600;
}

legend {
  margin-bottom: 8px;
  padding: 0;
}

fieldset {
  gap: 8px;
}

fieldset label {
  display: flex;
  gap: 10px;
  align-items: flex-start;
}

.hint {
  display: block;
  color: var(--text-muted);
}

.script {
  display: flex;
  flex-direction: column;
  max-height: 132px;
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

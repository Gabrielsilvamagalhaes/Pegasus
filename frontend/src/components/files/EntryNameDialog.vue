<script setup lang="ts">
import { computed, nextTick, ref, useId, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { EntryNaming } from '../../composables/files/useEntryNaming'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import { nameOf } from '../../services/files/filePath'
import { shownText } from '../../services/files/shownText'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks for the name of a new entry, or for another name of one. */
const props = defineProps<{ naming: EntryNaming }>()

const { t } = useI18n()
const textOf = useFilesFailureText()
const { question, failure, isBusy } = props.naming
const fieldId = useId()
const field = useTemplateRef<HTMLInputElement>('field')
const name = ref('')

const isOpen = computed({
  get: () => question.value !== null,
  set: (open) => {
    if (!open) question.value = null
  },
})
const kind = computed(() => question.value?.kind ?? 'file')
const oldName = computed(() => (question.value?.path ? nameOf(question.value.path) : ''))

/** Marks the name without its ending, which mostly stays. */
async function markName(): Promise<void> {
  // The dialog opens in the same update and gives the focus to its first button.
  await nextTick()
  field.value?.focus()
  const dot = name.value.lastIndexOf('.')
  field.value?.setSelectionRange(0, dot > 0 ? dot : name.value.length)
}
watch(
  question,
  (asked) => {
    if (!asked) return
    name.value = oldName.value
    void markName()
  },
  { flush: 'post' },
)
</script>

<template>
  <WindowDialog
    v-model:open="isOpen"
    :title="t(`files.name.${kind}.title`, { name: shownText(oldName) })"
  >
    <form @submit.prevent="naming.answer(name)">
      <p class="folder">{{ t('files.name.in', { folder: shownText(question?.folder ?? '') }) }}</p>
      <label :for="fieldId">{{ t('files.name.label') }}</label>
      <input
        :id="fieldId"
        ref="field"
        v-model="name"
        name="entry-name"
        autocomplete="off"
        autocapitalize="off"
        spellcheck="false"
      />
      <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
      <div class="actions">
        <button type="button" name="cancel-entry-name" @click="isOpen = false">
          {{ t('files.name.cancel') }}
        </button>
        <button type="submit" class="primary" name="submit-entry-name" :disabled="!name || isBusy">
          {{ t(`files.name.${kind}.submit`) }}
        </button>
      </div>
    </form>
  </WindowDialog>
</template>

<style scoped>
form {
  display: grid;
  gap: 8px;
}

.folder {
  color: var(--text-muted);
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
  margin-top: 6px;
}
</style>

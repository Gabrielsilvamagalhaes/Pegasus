<script setup lang="ts">
import { computed, nextTick, ref, useId, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import type { FileTexts } from '../../composables/files/useFileTexts'
import type { CallFailure } from '../../services/callFailure'
import { nameOf } from '../../services/files/filePath'
import { isShownWhole, shownText } from '../../services/files/shownText'
import type { OpenFile } from '../../types/files/openFile'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks where on the server a copy of the text goes. */
const props = defineProps<{ texts: FileTexts }>()
const file = defineModel<OpenFile | null>('file', { required: true })

const { t } = useI18n()
const textOf = useFilesFailureText()
const fieldId = useId()
const field = useTemplateRef<HTMLInputElement>('field')
const path = ref('')
const isBusy = ref(false)
const failure = ref<CallFailure | null>(null)
const isValid = computed(() => /^\/(.*[^/])$/.test(path.value))
const isOpen = computed({
  get: () => file.value !== null,
  set: (open) => {
    if (!open) file.value = null
  },
})
watch(
  file,
  async (now) => {
    failure.value = null
    // A path that is not shown as it is cannot be edited, so that field starts empty.
    path.value = now && isShownWhole(now.path) ? now.path : ''
    // The dialog opens in the same update and gives the focus to its first button.
    await nextTick()
    if (now) field.value?.focus()
  },
  { flush: 'post' },
)

async function onSubmit(): Promise<void> {
  if (!file.value || !isValid.value || isBusy.value) return
  isBusy.value = true
  failure.value = await props.texts.saveAs(file.value, path.value)
  isBusy.value = false
  if (!failure.value) file.value = null
}
</script>

<template>
  <WindowDialog
    v-model:open="isOpen"
    :title="t('files.saveCopy.title', { name: shownText(nameOf(file?.path ?? '')) })"
  >
    <form @submit.prevent="onSubmit">
      <label :for="fieldId">{{ t('files.saveCopy.label') }}</label>
      <input
        :id="fieldId"
        ref="field"
        v-model="path"
        name="copy-path"
        autocomplete="off"
        autocapitalize="off"
        spellcheck="false"
      />
      <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
      <p v-else class="hint">
        {{ t(isValid ? 'files.saveCopy.hint' : 'files.saveCopy.invalid') }}
      </p>
      <div class="actions">
        <button type="button" name="cancel-copy-path" @click="isOpen = false">
          {{ t('files.saveCopy.cancel') }}
        </button>
        <button type="submit" class="primary" name="save-copy" :disabled="!isValid || isBusy">
          {{ t('files.saveCopy.submit') }}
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

input {
  font-family: var(--font-terminal);
}

.hint {
  color: var(--text-muted);
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
  margin-top: 6px;
}
</style>

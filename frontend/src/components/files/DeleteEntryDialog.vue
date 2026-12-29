<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { EntryDeletion } from '../../composables/files/useEntryDeletion'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import { shownText } from '../../services/files/shownText'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks before something is deleted, and once more before the content of a folder is. */
const props = defineProps<{ deletion: EntryDeletion }>()

const { t } = useI18n()
const textOf = useFilesFailureText()
const { row, isNotEmpty, failure, isBusy } = props.deletion
const withContent = ref(false)

const isOpen = computed({
  get: () => row.value !== null,
  set: (open) => {
    if (!open && row.value) props.deletion.dismiss()
  },
})
const kind = computed(() => {
  if (row.value?.entry.isLink) return 'link'
  return row.value?.entry.kind === 'folder' ? 'folder' : 'file'
})
watch(row, () => {
  withContent.value = false
})
</script>

<template>
  <WindowDialog
    v-model:open="isOpen"
    :title="t('files.delete.title', { name: shownText(row?.entry.name ?? '') })"
  >
    <p class="path">{{ shownText(row?.path ?? '') }}</p>
    <p>{{ t(`files.delete.${kind}`) }}</p>
    <div v-if="isNotEmpty" class="content" role="alert">
      <p>{{ t('files.delete.notEmpty') }}</p>
      <label>
        <input v-model="withContent" type="checkbox" name="delete-content" :disabled="isBusy" />
        {{ t('files.delete.withContent') }}
      </label>
    </div>
    <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
    <div class="actions">
      <button type="button" name="keep-entry" @click="isOpen = false">
        {{ t(isBusy ? 'files.delete.stop' : 'files.delete.keep') }}
      </button>
      <button
        type="button"
        class="danger"
        name="confirm-delete"
        :disabled="isBusy || (isNotEmpty && !withContent)"
        @click="deletion.confirm(withContent)"
      >
        {{ t(isBusy ? 'files.delete.deleting' : 'files.delete.confirm') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.path {
  font: 12px / 1.5 var(--font-terminal);
  overflow-wrap: anywhere;
}

.content {
  display: grid;
  gap: 8px;
}

label {
  display: flex;
  gap: 8px;
  align-items: center;
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>

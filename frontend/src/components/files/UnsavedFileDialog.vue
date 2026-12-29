<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { nameOf } from '../../services/files/filePath'
import { shownText } from '../../services/files/shownText'
import type { OpenFile } from '../../types/files/openFile'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks before a file with a text that is not saved is closed. */
const file = defineModel<OpenFile | null>('file', { required: true })
const emit = defineEmits<{ save: [file: OpenFile]; discard: [file: OpenFile] }>()

const { t } = useI18n()
const isOpen = computed({
  get: () => file.value !== null,
  set: (open) => {
    if (!open) file.value = null
  },
})
</script>

<template>
  <WindowDialog
    v-model:open="isOpen"
    :title="t('files.unsaved.fileTitle', { name: shownText(nameOf(file?.path ?? '')) })"
  >
    <p>{{ t('files.unsaved.fileText') }}</p>
    <div class="actions">
      <button type="button" name="keep-file" @click="isOpen = false">
        {{ t('files.unsaved.keep') }}
      </button>
      <button type="button" class="danger" name="discard-file" @click="file && emit('discard', file)">
        {{ t('files.unsaved.discard') }}
      </button>
      <button type="button" class="primary" name="save-and-close" @click="file && emit('save', file)">
        {{ t('files.unsaved.save') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  justify-content: flex-end;
}
</style>

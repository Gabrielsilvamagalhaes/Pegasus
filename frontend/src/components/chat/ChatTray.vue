<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AttachedFile, AttachmentId } from '../../types/chat/attachment'
import AttachmentTile from './AttachmentTile.vue'

/** The files that go with the message the user writes. */
defineProps<{ files: readonly AttachedFile[] }>()
const emit = defineEmits<{ look: [file: AttachedFile]; remove: [id: AttachmentId] }>()

const { t } = useI18n()
</script>

<template>
  <!-- biome-ignore lint/a11y/useSemanticElements: a fieldset would bring its own look -->
  <div class="tray" role="group" :aria-label="t('attachments.tray')">
    <AttachmentTile
      v-for="file in files"
      :key="file.id"
      :file="file"
      :picture="file.preview"
      can-remove
      @look="emit('look', file)"
      @remove="emit('remove', file.id)"
    />
  </div>
</template>

<style scoped>
/* Two rows and what shows that there is more. */
.tray {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  max-height: 140px;
  padding: 8px 8px 0;
  overflow-y: auto;
}
</style>

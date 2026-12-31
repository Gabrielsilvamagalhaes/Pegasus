<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useChatAttachmentStore } from '../../stores/chat/useChatAttachmentStore'
import type { ChatAttachment } from '../../types/chat/attachment'
import AttachmentTile from './AttachmentTile.vue'

/** The files of a sent message. After a restart only their names are left. */
defineProps<{ files: readonly ChatAttachment[] }>()

const { t } = useI18n()
const store = useChatAttachmentStore()
</script>

<template>
  <!-- biome-ignore lint/a11y/useSemanticElements: a fieldset would bring its own look -->
  <div class="sent" role="group" :aria-label="t('attachments.sent')">
    <AttachmentTile
      v-for="file in files"
      :key="file.id"
      :file="file"
      :picture="store.pictureOf(file.id)"
      @look="store.seen = file"
    />
  </div>
</template>

<style scoped>
.sent {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  justify-content: flex-end;
  min-width: 0;
}

.sent > .picture {
  width: 208px;
  max-width: 100%;
  height: 130px;
  border-radius: 10px;
}
</style>

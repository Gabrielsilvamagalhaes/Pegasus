<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAttachmentNote } from '../../composables/chat/useAttachmentNote'
import type { ChatAttachment } from '../../types/chat/attachment'
import WindowIcon from '../icons/WindowIcon.vue'
import DialogBody from '../window/DialogBody.vue'

/** An attached image, as large as the window lets it be. */
defineProps<{ file: ChatAttachment; picture: string }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const noteOf = useAttachmentNote()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
onMounted(() => dialog.value?.showModal())

/** The content fills the dialog, so a click on the dialog itself is one beside it. */
function onDialogClick(event: MouseEvent): void {
  if (event.target === dialog.value) dialog.value?.close()
}
</script>

<template>
  <!-- biome-ignore lint/a11y/useKeyWithClickEvents: Escape closes a dialog by itself -->
  <dialog
    ref="dialog"
    data-glass="over"
    :aria-label="file.name"
    @click="onDialogClick"
    @close="emit('close')"
  >
    <DialogBody>
    <div class="whole">
      <div class="heading">
        <strong>{{ file.name }}</strong>
        <span class="note">{{ noteOf(file, picture) }}</span>
        <button
          type="button"
          class="icon"
          name="close-preview"
          autofocus
          :aria-label="t('window.closeDialog')"
          :title="t('window.closeDialog')"
          @click="dialog?.close()"
        >
          <WindowIcon name="close" />
        </button>
      </div>
      <img :src="picture" :alt="file.name" />
    </div>
    </DialogBody>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(860px, 100% - 32px);
  max-width: none;
}

/* The image goes to the edges, over the padding of DialogBody.vue. */
.whole {
  flex: none;
  margin: -20px;
}

.heading {
  display: flex;
  gap: 10px;
  align-items: center;
  min-height: 46px;
  padding: 0 8px 0 16px;
}

strong {
  min-width: 0;
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.note {
  flex: 1;
  color: var(--text-muted);
  font-size: 12px;
  white-space: nowrap;
}

img {
  display: block;
  width: 100%;
  height: min(530px, 70vh);
  background: var(--surface);
  object-fit: contain;
}
</style>

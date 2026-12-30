<script setup lang="ts">
import { onBeforeUnmount, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { windowCloseServiceKey } from '../../services/tabs/windowCloseService'
import DialogBody from '../window/DialogBody.vue'

const { t } = useI18n()
const service = injectRequired(windowCloseServiceKey)
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const activeSessions = ref(0)
const unsavedFiles = ref(0)

// A modal dialog keeps the keyboard away from the shells underneath.
const stopListening = service.onCloseRequested((sessions, files) => {
  activeSessions.value = sessions
  unsavedFiles.value = files
  if (dialog.value && !dialog.value.open) dialog.value.showModal()
})
onBeforeUnmount(stopListening)
</script>

<template>
  <dialog ref="dialog" data-glass="over">
    <DialogBody>
      <p v-if="activeSessions">{{ t('tabs.closeWindow.question', activeSessions) }}</p>
      <p v-if="unsavedFiles">{{ t('tabs.closeWindow.unsaved', unsavedFiles) }}</p>
      <div class="actions">
        <button type="button" name="keep-window" autofocus @click="dialog?.close()">
          {{ t('tabs.closeWindow.keep') }}
        </button>
        <button type="button" name="confirm-window-close" @click="service.confirmClose()">
          {{ t('tabs.closeWindow.confirm') }}
        </button>
      </div>
    </DialogBody>
  </dialog>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>

<script setup lang="ts">
import { onBeforeUnmount, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { windowCloseServiceKey } from '../../services/tabs/windowCloseService'

const { t } = useI18n()
const service = injectRequired(windowCloseServiceKey)
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const activeSessions = ref(0)

// A modal dialog keeps the keyboard away from the shells underneath.
const stopListening = service.onCloseRequested((count) => {
  activeSessions.value = count
  if (dialog.value && !dialog.value.open) dialog.value.showModal()
})
onBeforeUnmount(stopListening)
</script>

<template>
  <dialog ref="dialog">
    <p>{{ t('tabs.closeWindow.question', activeSessions) }}</p>
    <div class="actions">
      <button type="button" name="keep-window" autofocus @click="dialog?.close()">
        {{ t('tabs.closeWindow.keep') }}
      </button>
      <button type="button" name="confirm-window-close" @click="service.confirmClose()">
        {{ t('tabs.closeWindow.confirm') }}
      </button>
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  max-width: min(420px, 100% - 32px);
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-raised);
  color: var(--text);
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

button {
  padding: 8px 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>

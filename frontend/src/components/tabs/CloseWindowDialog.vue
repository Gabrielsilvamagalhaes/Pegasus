<script setup lang="ts">
import { computed, onBeforeUnmount, shallowRef, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { comesBack } from '../../services/lasttabs/comesBack'
import { type WindowLosses, windowCloseServiceKey } from '../../services/tabs/windowCloseService'
import { useLastTabsStore } from '../../stores/lasttabs/useLastTabsStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import DialogBody from '../window/DialogBody.vue'

const { t } = useI18n()
const service = injectRequired(windowCloseServiceKey)
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const losses = shallowRef<WindowLosses>({ activeSessions: 0, unsavedFiles: 0, unappliedChanges: 0 })

const choice = useLastTabsStore()
const tabs = useTabStore()
const comeBack = computed(() => choice.isOn && tabs.tabs.some(comesBack))

// A modal dialog keeps the keyboard away from the shells underneath.
const stopListening = service.onCloseRequested((requested) => {
  losses.value = requested
  if (dialog.value && !dialog.value.open) dialog.value.showModal()
})
onBeforeUnmount(stopListening)
</script>

<template>
  <dialog ref="dialog" data-glass="over">
    <DialogBody>
      <p v-if="losses.activeSessions">
        {{ t('tabs.closeWindow.question', losses.activeSessions) }}
      </p>
      <p v-if="losses.unsavedFiles">{{ t('tabs.closeWindow.unsaved', losses.unsavedFiles) }}</p>
      <p v-if="losses.unappliedChanges">
        {{ t('tabs.closeWindow.unapplied', losses.unappliedChanges) }}
      </p>
      <p v-if="comeBack" class="come-back">{{ t('lasttabs.comeBack') }}</p>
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
.come-back {
  color: var(--text-muted);
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>

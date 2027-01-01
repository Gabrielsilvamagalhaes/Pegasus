<script setup lang="ts">
import { computed, inject, onBeforeUnmount, shallowRef, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentNames } from '../../composables/chatagents/useAgentNames'
import { useComeBackText } from '../../composables/chatagents/useComeBackText'
import { chatAgentsServiceKey } from '../../services/chatagents/chatAgentsService'
import { injectRequired } from '../../services/injectRequired'
import { type WindowLosses, windowCloseServiceKey } from '../../services/tabs/windowCloseService'
import DialogBody from '../window/DialogBody.vue'

const { t } = useI18n()
const service = injectRequired(windowCloseServiceKey)
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const losses = shallowRef<WindowLosses>({
  activeSessions: 0,
  unsavedFiles: 0,
  unappliedChanges: 0,
  workingAgents: [],
  isSeveral: false,
})

const comeBackText = useComeBackText(inject(chatAgentsServiceKey, null))
const namesOf = useAgentNames()
const workingText = computed(() => {
  const { workingAgents, isSeveral } = losses.value
  if (!workingAgents.length) return ''
  if (!isSeveral) return t('chatagents.quitting.one')
  return t('chatagents.quitting.several', { names: namesOf(workingAgents) }, workingAgents.length)
})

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
      <p v-if="workingText">{{ workingText }}</p>
      <p v-if="losses.activeSessions">
        {{ t('tabs.closeWindow.question', losses.activeSessions) }}
      </p>
      <p v-if="losses.unsavedFiles">{{ t('tabs.closeWindow.unsaved', losses.unsavedFiles) }}</p>
      <p v-if="losses.unappliedChanges">
        {{ t('tabs.closeWindow.unapplied', losses.unappliedChanges) }}
      </p>
      <p v-if="comeBackText" class="come-back">{{ comeBackText }}</p>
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

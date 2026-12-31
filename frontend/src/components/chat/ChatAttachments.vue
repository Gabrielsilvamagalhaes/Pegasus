<script setup lang="ts">
import type { ChatAttachments } from '../../composables/chat/useChatAttachments'
import { useFailureText } from '../../composables/useFailureText'
import { useChatAttachmentStore } from '../../stores/chat/useChatAttachmentStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { AttachmentId } from '../../types/chat/attachment'
import AttachmentRefusals from './AttachmentRefusals.vue'
import ChatTray from './ChatTray.vue'

/** What stands above the text the user writes: the files, and those that did not fit. */
const props = defineProps<{ attachments: ChatAttachments }>()

const textOf = useFailureText()
const store = useChatAttachmentStore()
const panel = useChatPanelStore()
const { tray, failure } = props.attachments

// The button that had the focus goes away.
function onRemove(id: AttachmentId): void {
  props.attachments.remove(id)
  panel.isFieldWanted = true
}
function onDismiss(): void {
  props.attachments.dismissRefusals()
  panel.isFieldWanted = true
}
</script>

<template>
  <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
  <AttachmentRefusals v-if="tray.refusals.length" :refusals="tray.refusals" @dismiss="onDismiss" />
  <ChatTray
    v-if="tray.files.length"
    :files="tray.files"
    @look="store.seen = $event"
    @remove="onRemove"
  />
</template>

<style scoped>
.failure {
  padding: 8px 12px 0;
}
</style>

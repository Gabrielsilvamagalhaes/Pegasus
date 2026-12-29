<script setup lang="ts">
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { ChatItem } from '../../types/chat/chat'
import ChatCommandRow from './ChatCommandRow.vue'
import ChatToolLine from './ChatToolLine.vue'
import MarkdownText from './MarkdownText.vue'

/** One line of the chat, whatever it is. */
defineProps<{ item: ChatItem; canShow: boolean; clipboard: TerminalClipboard }>()
const emit = defineEmits<{ show: [] }>()
</script>

<template>
  <div v-if="item.kind === 'user'" class="user"><p>{{ item.text }}</p></div>
  <MarkdownText v-else-if="item.kind === 'agent'" :text="item.text" :clipboard="clipboard" />
  <ChatCommandRow
    v-else-if="item.kind === 'command'"
    :item="item"
    :can-show="canShow"
    @show="emit('show')"
  />
  <ChatToolLine v-else :item="item" />
</template>

<style scoped>
.user {
  display: flex;
  justify-content: flex-end;
}

.user p {
  max-width: 88%;
  padding: 8px 12px;
  border-radius: 10px 10px 3px;
  background: var(--surface-selected);
  line-height: 1.5;
  user-select: text;
  white-space: pre-wrap;
}
</style>

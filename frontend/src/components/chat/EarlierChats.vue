<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEarlierChats } from '../../composables/chat/useEarlierChats'
import { useFailureText } from '../../composables/useFailureText'
import type { ChatService } from '../../services/chat/chatService'
import type { ChatId } from '../../types/chat/chat'
import EarlierChatRow from './EarlierChatRow.vue'

/** The chats the user can go on with. Deleting one asks first, in its place. */
const props = defineProps<{
  service: ChatService
  openId: ChatId
  /** Whether the agents of a chat come back with it. */
  hasAgents: boolean
  /** Deletes a chat and says whether that went well. */
  remove: (id: ChatId) => Promise<boolean>
}>()
const emit = defineEmits<{ open: [id: ChatId] }>()

const { t } = useI18n()
const textOf = useFailureText()
const { chats, failure, drop } = useEarlierChats(props.service)
const asking = ref<ChatId | null>(null)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

async function onDeleteConfirm(id: ChatId): Promise<void> {
  if (await props.remove(id)) drop(id)
  asking.value = null
}
</script>

<template>
  <section :aria-label="t('chat.earlier.title')">
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <p v-else-if="chats && !chats.length">{{ t('chat.earlier.empty') }}</p>
    <ul v-if="chats?.length">
      <EarlierChatRow
        v-for="chat in chats"
        :key="chat.id"
        :chat="chat"
        :agents="hasAgents ? chat.agents : 1"
        :is-open="chat.id === openId"
        :is-asking="chat.id === asking"
        @open="emit('open', chat.id)"
        @ask="asking = chat.id"
        @keep="asking = null"
        @confirm="onDeleteConfirm(chat.id)"
      />
    </ul>
  </section>
</template>

<style scoped>
section {
  flex: 1;
  min-height: 0;
  padding: 8px;
  overflow-y: auto;
}

p {
  padding: 6px;
}

p:not(.failure) {
  color: var(--text-muted);
}

ul {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 2px;
  padding: 0;
  list-style: none;
}
</style>

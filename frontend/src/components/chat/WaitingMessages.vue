<script setup lang="ts">
import { useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useElementHeight } from '../../composables/useElementHeight'
import type { ChatWaitingMessage } from '../../types/chat/chat'
import GlassPlate from '../glass/GlassPlate.vue'
import WaitingMessage from './WaitingMessage.vue'

/** What the agent did not read yet, in a card that floats over the end of the chat. */
defineProps<{ messages: readonly ChatWaitingMessage[]; isAsking: boolean }>()
const emit = defineEmits<{
  edit: [message: ChatWaitingMessage]
  remove: [message: ChatWaitingMessage]
  sendNow: [message: ChatWaitingMessage]
}>()
/** How much of the chat it covers, in pixels. */
const covered = defineModel<number>('covered', { required: true })

const { t } = useI18n()
/** Between the card and the field, and between the chat and the card. */
const distance = 10
const height = useElementHeight(useTemplateRef<HTMLElement>('card'))
watch(height, (now) => {
  covered.value = now && now + distance
})
</script>

<template>
  <section
    v-if="messages.length"
    ref="card"
    class="waiting"
    data-glass="over"
    :aria-label="t('chat.waiting.label')"
  >
    <GlassPlate />
    <ul>
      <WaitingMessage
        v-for="message in messages"
        :key="message.id"
        :message="message"
        :is-asking="isAsking"
        @edit="emit('edit', message)"
        @remove="emit('remove', message)"
        @send-now="emit('sendNow', message)"
      />
    </ul>
  </section>
</template>

<style scoped>
.waiting {
  position: absolute;
  z-index: 1;
  right: 0;
  bottom: calc(100% + 10px);
  left: 0;
  border: 1px solid var(--field-border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-selected) 40%, var(--surface-raised));
  box-shadow: 0 10px 28px rgb(18 22 31 / 60%);
}

/* It scrolls and not the card, which would cut off its glass. */
ul {
  max-height: min(228px, 40vh);
  margin: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatWaitingMessage } from '../../types/chat/chat'
import WindowIcon from '../icons/WindowIcon.vue'

/** One message that waits for the agent, and what can still be done with it. */
const props = defineProps<{
  message: ChatWaitingMessage
  /** Whether the agent waits for an approval of the user. */
  isAsking: boolean
}>()
const emit = defineEmits<{ edit: []; remove: []; sendNow: [] }>()

const { t } = useI18n()
const text = computed(() => {
  const { text: written, attachments } = props.message
  return (
    written.trim() ||
    t('chat.waiting.filesOnly', { names: attachments.map(({ name }) => name).join(', ') })
  )
})
const files = computed(() => (props.message.text.trim() ? props.message.attachments : []))
const moment = computed(() => {
  if (props.message.isUrgent) return t('chat.waiting.now')
  if (props.message.skill) return t('chat.waiting.afterAnswer')
  return t(props.isAsking ? 'chat.waiting.onDecision' : 'chat.waiting.nextStep')
})
</script>

<template>
  <li>
    <p class="text" :title="text">{{ text }}</p>
    <p v-if="files.length" class="files">
      <WindowIcon name="clip" :size="13" />
      <span>{{ files.map(({ name }) => name).join(', ') }}</span>
    </p>
    <div class="line">
      <p class="moment" role="status"><WindowIcon name="clock" :size="13" />{{ moment }}</p>
      <template v-if="!message.isUrgent">
        <button
          type="button"
          class="icon"
          name="edit-waiting"
          :aria-label="t('chat.waiting.editOne', { text })"
          :title="t('chat.waiting.edit')"
          @click="emit('edit')"
        >
          <WindowIcon name="pencil" :size="14" />
        </button>
        <button
          type="button"
          class="icon"
          name="remove-waiting"
          :aria-label="t('chat.waiting.removeOne', { text })"
          :title="t('chat.waiting.remove')"
          @click="emit('remove')"
        >
          <WindowIcon name="close" :size="14" />
        </button>
        <button
          type="button"
          class="now small"
          name="send-waiting-now"
          :aria-label="t('chat.waiting.sendNowOne', { text })"
          :title="t('chat.waiting.sendNowHint')"
          @click="emit('sendNow')"
        >
          {{ t('chat.waiting.sendNow') }}
        </button>
      </template>
    </div>
  </li>
</template>

<style scoped>
li {
  display: grid;
  gap: 4px;
  min-width: 0;
  padding: 8px 6px 6px 12px;
}

li + li {
  border-top: 1px solid var(--border);
}

.text {
  display: -webkit-box;
  overflow: hidden;
  padding-right: 6px;
  line-height: 18px;
  overflow-wrap: anywhere;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.files,
.moment {
  display: flex;
  gap: 5px;
  align-items: center;
  min-width: 0;
  color: var(--text-muted);
  font-size: 12px;
  line-height: 18px;
  white-space: nowrap;
}

.files span {
  overflow: hidden;
  text-overflow: ellipsis;
}

.line {
  display: flex;
  gap: 2px;
  align-items: center;
  min-width: 0;
  min-height: 26px;
}

.moment {
  flex: 1;
}

.icon {
  flex: none;
  width: 26px;
  min-height: 26px;
  color: var(--text-muted);
}

.now {
  flex: none;
  min-height: 26px;
  margin-left: 4px;
  padding: 0 9px;
  border-color: var(--field-border);
  background: var(--surface-selected);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}
</style>

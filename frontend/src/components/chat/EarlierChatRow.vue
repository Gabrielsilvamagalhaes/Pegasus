<script setup lang="ts">
import { computed, nextTick, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatSummary } from '../../types/chat/chat'
import WindowIcon from '../icons/WindowIcon.vue'

const props = defineProps<{
  chat: ChatSummary
  /** How many agents come back with it. */
  agents: number
  isOpen: boolean
  isAsking: boolean
}>()
const emit = defineEmits<{ open: []; ask: []; keep: []; confirm: [] }>()

const { t } = useI18n()
const time = computed(() => new Date(props.chat.updatedAt))
const shownTime = computed(() =>
  time.value.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }),
)
const question = computed(() => t('chat.earlier.ask', { title: props.chat.title }))
const keep = useTemplateRef<HTMLButtonElement>('keep')
const trash = useTemplateRef<HTMLButtonElement>('trash')

/** The focus goes to the way back, never to the button that deletes. */
async function onTrashClick(): Promise<void> {
  emit('ask')
  await nextTick()
  keep.value?.focus()
}
async function onKeepClick(): Promise<void> {
  emit('keep')
  await nextTick()
  trash.value?.focus()
}
</script>

<template>
  <li :class="{ current: isOpen }">
    <fieldset v-if="isAsking" class="question" :aria-label="question">
      <p>{{ question }}</p>
      <p class="muted">{{ t('chat.earlier.copy') }}</p>
      <div class="answers">
        <button ref="keep" type="button" class="small" name="keep-chat" @click="onKeepClick">
          {{ t('chat.earlier.keep') }}
        </button>
        <button type="button" class="small danger" name="delete-chat" @click="emit('confirm')">
          {{ t('chat.earlier.delete') }}
        </button>
      </div>
    </fieldset>
    <template v-else>
      <button
        type="button"
        class="open quiet"
        name="open-chat"
        :aria-current="isOpen || undefined"
        @click="emit('open')"
      >
        <span class="title">{{ chat.title }}</span>
        <span class="muted second">
          <time :datetime="time.toISOString()">{{ shownTime }}</time>
          <span v-if="agents > 1" class="team">
            <WindowIcon name="agents" :size="13" />
            {{ t('chatagents.returning.count', { count: agents }) }}
          </span>
        </span>
      </button>
      <button
        ref="trash"
        type="button"
        class="icon"
        name="ask-delete-chat"
        :aria-label="t('chat.earlier.deleteOne', { title: chat.title })"
        :title="t('chat.earlier.delete')"
        @click="onTrashClick"
      >
        <WindowIcon name="trash" />
      </button>
    </template>
  </li>
</template>

<style scoped>
li {
  display: flex;
  align-items: center;
  border-radius: var(--radius);
}

.current {
  background: var(--surface-raised);
}

.open {
  display: grid;
  flex: 1;
  grid-template-columns: minmax(0, 1fr);
  gap: 1px;
  min-width: 0;
  min-height: 48px;
  padding: 6px 8px;
  text-align: left;
}

.title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.second,
.team {
  display: flex;
  gap: 4px;
  align-items: center;
}

.team {
  margin-left: auto;
  color: var(--text);
}

.muted {
  color: var(--text-muted);
  font-weight: 400;
  font-size: 12px;
}

/* A title can be one long word. */
.question {
  overflow-wrap: anywhere;
  display: grid;
  gap: 6px;
  width: 100%;
  padding: 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
}

.answers {
  display: flex;
  gap: 8px;
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'

/** The title of the chat and the ways to another one. They never move. */
defineProps<{ title: string; isListOpen: boolean }>()
const emit = defineEmits<{ toggleList: []; startNew: []; close: [] }>()
/** More buttons, before the ways to another chat. */
defineSlots<{ default?(): unknown }>()

const { t } = useI18n()
</script>

<template>
  <header>
    <h2 :title="title">{{ title || t('chat.title') }}</h2>
    <slot />
    <button
      type="button"
      class="icon"
      name="earlier-chats"
      :aria-expanded="isListOpen"
      :aria-label="t('chat.earlier.title')"
      :title="t('chat.earlier.title')"
      @click="emit('toggleList')"
    >
      <WindowIcon name="history" :size="17" />
    </button>
    <button
      type="button"
      class="icon"
      name="new-chat"
      :aria-label="t('chat.startNew')"
      :title="t('chat.startNew')"
      @click="emit('startNew')"
    >
      <WindowIcon name="plus" :size="17" />
    </button>
    <button
      type="button"
      class="icon"
      name="close-chat"
      :aria-label="t('chat.close')"
      :title="t('chat.close')"
      @click="emit('close')"
    >
      <WindowIcon name="close" :size="17" />
    </button>
  </header>
</template>

<style scoped>
header {
  position: relative;
  display: flex;
  flex: none;
  align-items: center;
  height: 44px;
  padding: 0 6px 0 14px;
  border-bottom: 1px solid var(--border);
}

h2 {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font: 600 13px / 1.4 var(--font-ui);
  text-overflow: ellipsis;
  white-space: nowrap;
}

button[aria-expanded="true"] {
  background: var(--surface-selected);
  color: var(--text);
}
</style>

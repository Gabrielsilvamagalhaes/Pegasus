<script setup lang="ts">
import { nextTick, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import WindowIcon from '../icons/WindowIcon.vue'

const { t } = useI18n()
const chat = useChatPanelStore()
const button = useTemplateRef<HTMLButtonElement>('button')

// The focus comes back to what opened the chat, after a terminal that was brought to the
// front with it could take the keys: see useSessionReveal.ts.
watch(
  () => chat.isOpen,
  async (isOpen) => {
    if (isOpen) return
    await nextTick()
    button.value?.focus()
  },
  { flush: 'post' },
)
</script>

<template>
  <button
    ref="button"
    type="button"
    class="quiet"
    name="toggle-chat"
    :aria-expanded="chat.isOpen"
    :aria-label="t('chat.title')"
    :title="t('chat.title')"
    @click="chat.toggle()"
  >
    <WindowIcon name="chat" :size="17" />
    <span>{{ t('chat.title') }}</span>
  </button>
</template>

<style scoped>
button {
  min-height: 28px;
  padding: 0 10px;
}

button[aria-expanded="true"] {
  background: var(--surface-selected);
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  button {
    width: 32px;
    padding: 0;
  }

  span {
    display: none;
  }
}
</style>

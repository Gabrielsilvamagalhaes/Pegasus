<script setup lang="ts">
import { inject, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWidthDrag } from '../../composables/window/useWidthDrag'
import { chatWidthStorageKey } from '../../services/window/chatWidthStorage'
import { chatWidths, useChatPanelStore } from '../../stores/window/useChatPanelStore'

/** The place of the chat beside the terminal, as wide as the user wants it. */
defineSlots<{ default(): unknown }>()

const { t } = useI18n()
const chat = useChatPanelStore()
// Optional: without it the chat starts with its usual width each time.
const storage = inject(chatWidthStorageKey, null)
if (storage) chat.load(storage)

const frame = useTemplateRef<HTMLElement>('frame')
const { isDragging, onHandleDown, onHandleMove, onHandleUp, onHandleKey } = useWidthDrag({
  shownWidth: () => frame.value?.offsetWidth || chat.width,
  resize: chat.resize,
  done: () => storage && chat.keep(storage),
})

function onHandleDoubleClick(): void {
  chat.resize(chatWidths.usual)
  if (storage) chat.keep(storage)
}
</script>

<template>
  <aside
    ref="frame"
    class="chat"
    :class="{ dragging: isDragging }"
    :aria-label="t('chat.title')"
    :style="{ '--chat-width': `${chat.width}px` }"
  >
    <!-- A drag marks no text: the selection would begin with mousedown. -->
    <!-- biome-ignore lint/a11y/useSemanticElements: an hr cannot be moved -->
    <div
      class="handle"
      role="separator"
      tabindex="0"
      aria-orientation="vertical"
      :aria-label="t('chat.width')"
      :aria-valuenow="chat.width"
      :aria-valuemin="chatWidths.narrowest"
      :aria-valuemax="chatWidths.widest"
      :title="t('chat.width')"
      @mousedown.prevent
      @pointerdown="onHandleDown"
      @pointermove="onHandleMove"
      @pointerup="onHandleUp"
      @pointercancel="onHandleUp"
      @keydown="onHandleKey"
      @dblclick="onHandleDoubleClick"
    />
    <div class="content"><slot /></div>
  </aside>
</template>

<style scoped>
/* The terminal keeps its least width: see .main in WindowShell.vue. */
.chat {
  position: relative;
  flex: 0 1 var(--chat-width);
  min-width: 0;
  margin: 0 8px 8px 0;
}

.content {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
}

/* In the gap between the terminal and the chat, and a little over both. */
.handle {
  position: absolute;
  z-index: 1;
  inset: 0 auto 0 -10px;
  width: 12px;
  cursor: col-resize;
  touch-action: none;
}

.handle::after {
  position: absolute;
  inset: 10px 4px 10px 5px;
  border-radius: 2px;
  content: "";
}

.handle:hover::after,
.handle:focus-visible::after,
.dragging .handle::after {
  background: var(--you);
}

.handle:focus-visible {
  outline: none;
}

/* Over the terminal, which would get too narrow beside it. */
@media (max-width: 1000px) {
  .chat {
    position: absolute;
    z-index: 40;
    inset: 0 0 0 auto;
    width: var(--chat-width);
    max-width: calc(100% - 48px);
    box-shadow: -8px 0 24px rgb(18 22 31 / 60%);
  }
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  .chat {
    width: 100%;
    max-width: none;
    margin: 0;
  }

  .content {
    border-width: 1px 0 0;
    border-radius: 0;
  }

  .handle {
    display: none;
  }
}
</style>

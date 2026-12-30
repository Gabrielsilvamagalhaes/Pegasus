<script setup lang="ts">
import { inject, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEdgeDrag } from '../../composables/window/useEdgeDrag'
import { editorShareStorageKey } from '../../services/window/editorShareStorage'
import { editorShares, useEditorShareStore } from '../../stores/window/useEditorShareStore'

/** The box of the editor, as high as the user wants it. */
defineSlots<{ default(): unknown }>()

const { t } = useI18n()
const split = useEditorShareStore()
// Optional: without it the editor starts with its usual height each time.
const storage = inject(editorShareStorageKey, null)
if (storage) split.load(storage)

const frame = useTemplateRef<HTMLElement>('frame')
const { isDragging, onHandleDown, onHandleMove, onHandleUp, onHandleKey } = useEdgeDrag('bottom', {
  shownSize: () => frame.value?.offsetHeight ?? 0,
  resize: (pixels) => {
    const whole = frame.value?.parentElement?.offsetHeight
    if (whole) split.resize((pixels / whole) * 100)
  },
  done: () => storage && split.keep(storage),
})

function onHandleDoubleClick(): void {
  split.resize(editorShares.usual)
  if (storage) split.keep(storage)
}
</script>

<template>
  <section
    ref="frame"
    class="frame"
    data-glass="content"
    :class="{ dragging: isDragging }"
    :aria-label="t('files.editor.tabs')"
    :style="{ '--share': `${split.share}%` }"
  >
    <slot />
    <!-- biome-ignore lint/a11y/useSemanticElements: an hr cannot be moved -->
    <div
      class="handle"
      role="separator"
      tabindex="0"
      aria-orientation="horizontal"
      :aria-label="t('files.editor.height')"
      :aria-valuenow="Math.round(split.share)"
      :aria-valuemin="editorShares.least"
      :aria-valuemax="editorShares.most"
      :title="t('files.editor.height')"
      @pointerdown="onHandleDown"
      @pointermove="onHandleMove"
      @pointerup="onHandleUp"
      @pointercancel="onHandleUp"
      @keydown="onHandleKey"
      @dblclick="onHandleDoubleClick"
    />
  </section>
</template>

<style scoped>
/* The terminal and the bar under it keep their least height. It shrinks for a question
   of the agent, which asks for more: see ApprovalPrompt.vue. */
.frame {
  position: relative;
  display: flex;
  flex: 0 1 var(--share);
  flex-direction: column;
  min-height: 0;
  max-height: calc(100% - 140px);
  border-bottom: 1px solid var(--border);
}

/* Over the border, above what xterm draws under it. */
.handle {
  position: absolute;
  z-index: 11;
  inset: auto 0 -6px;
  height: 11px;
  cursor: row-resize;
  touch-action: none;
}

.handle::after {
  position: absolute;
  inset: 4px 0;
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

/* A drag marks no text. */
.dragging {
  user-select: none;
}
</style>

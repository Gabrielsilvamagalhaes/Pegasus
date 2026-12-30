<script setup lang="ts">
import { useTemplateRef } from 'vue'
import { useWidthDrag } from '../../composables/window/useWidthDrag'
import type { StoredNumber } from '../../services/window/storedNumber'
import type { PanelWidth, PanelWidths } from '../../stores/window/panelWidth'

/** What the frame needs of the store of its panel, which gives the width without its ref. */
type FramedPanel = Omit<PanelWidth, 'width'> & { width: number }

/** The place of a panel beside the terminal, as wide as the user wants it. */
const props = defineProps<{
  title: string
  widthLabel: string
  panel: FramedPanel
  widths: PanelWidths
  /** Without it the panel starts with its usual width each time. */
  storage: StoredNumber | null
}>()
defineSlots<{ default(): unknown }>()

if (props.storage) props.panel.load(props.storage)

const keep = () => props.storage && props.panel.keep(props.storage)
const frame = useTemplateRef<HTMLElement>('frame')
const { isDragging, onHandleDown, onHandleMove, onHandleUp, onHandleKey } = useWidthDrag({
  shownWidth: () => frame.value?.offsetWidth || props.panel.width,
  resize: (pixels) => props.panel.resize(pixels),
  done: keep,
})

function onHandleDoubleClick(): void {
  props.panel.resize(props.widths.usual)
  keep()
}
</script>

<template>
  <aside
    ref="frame"
    class="side-panel"
    :class="{ dragging: isDragging }"
    :aria-label="title"
    :style="{ '--side-width': `${panel.width}px` }"
  >
    <!-- A drag marks no text: the selection would begin with mousedown. -->
    <!-- biome-ignore lint/a11y/useSemanticElements: an hr cannot be moved -->
    <div
      class="handle"
      role="separator"
      tabindex="0"
      aria-orientation="vertical"
      :aria-label="widthLabel"
      :aria-valuenow="panel.width"
      :aria-valuemin="widths.narrowest"
      :aria-valuemax="widths.widest"
      :title="widthLabel"
      @mousedown.prevent
      @pointerdown="onHandleDown"
      @pointermove="onHandleMove"
      @pointerup="onHandleUp"
      @pointercancel="onHandleUp"
      @keydown="onHandleKey"
      @dblclick="onHandleDoubleClick"
    />
    <div class="content" data-glass="content"><slot /></div>
  </aside>
</template>

<style scoped src="./sidePanel.css"></style>
<style scoped>
/* In the gap between the terminal and the panel, and a little over both. */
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

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  .handle {
    display: none;
  }
}
</style>

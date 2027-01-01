<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSplitLineDrag } from '../../composables/tabs/useSplitLineDrag'
import { areaStyle } from '../../services/tabs/areaStyle'
import type { SplitLine } from '../../types/tabs/split'

/** The line between two terminals. Dragging it gives one of them more room. */
const props = defineProps<{ line: SplitLine; area: HTMLElement | null }>()

const { t } = useI18n()
const { isDragging, onLineDown, onLineMove, onLineUp, onLineKey, onLineDoubleClick } =
  useSplitLineDrag(
    () => props.line,
    () => props.area,
  )
const place = computed(() => {
  const { way, share, box } = props.line
  return areaStyle(
    way === 'row'
      ? { ...box, left: box.left + box.width * share, width: 0 }
      : { ...box, top: box.top + box.height * share, height: 0 },
  )
})
</script>

<template>
  <!-- The press leaves the keyboard in the terminal. Tab still reaches the line. -->
  <!-- biome-ignore lint/a11y/useSemanticElements: an hr cannot be moved -->
  <div
    class="line"
    :class="[line.way, { dragging: isDragging }]"
    :style="place"
    role="separator"
    tabindex="0"
    :aria-orientation="line.way === 'row' ? 'vertical' : 'horizontal'"
    :aria-label="t('split.line.size')"
    :aria-valuenow="Math.round(line.share * 100)"
    aria-valuemin="0"
    aria-valuemax="100"
    :title="t('split.line.title')"
    @mousedown.prevent
    @pointerdown="onLineDown"
    @pointermove="onLineMove"
    @pointerup="onLineUp"
    @pointercancel="onLineUp"
    @keydown="onLineKey"
    @dblclick="onLineDoubleClick"
  />
</template>

<style scoped>
/* One pixel of line in a wider place to hold it, just before the mark of the keyboard on
   the heading under it. Above what is over the terminals. */
.line {
  position: absolute;
  z-index: 12;
  pointer-events: auto;
  touch-action: none;
}

.row {
  min-width: 9px;
  margin-left: -5px;
  cursor: col-resize;
}

.column {
  min-height: 9px;
  margin-top: -5px;
  cursor: row-resize;
}

.line::after {
  position: absolute;
  background: var(--border);
  content: "";
  inset: 0 4px;
}

.column::after {
  inset: 4px 0;
}

.line:hover::after,
.line:focus-visible::after,
.dragging::after {
  outline: 1px solid var(--you);
  background: var(--you);
}

.line:focus-visible {
  outline: none;
}
</style>

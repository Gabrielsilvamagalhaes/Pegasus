<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { areaStyle } from '../../services/tabs/areaStyle'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabDragStore } from '../../stores/tabs/useTabDragStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { newPaneId } from '../../types/tabs/split'
import NewPane from './NewPane.vue'
import SplitLineHandle from './SplitLineHandle.vue'
import TabDropZone from './TabDropZone.vue'

/** What a split has beside its terminals: the lines, the new pane and the dragged tab. */

const split = useSplitStore()
const tabs = useTabStore()
const drag = useTabDragStore()
const area = useTemplateRef<HTMLElement>('area')
/** Whether what is dragged is a terminal, with one in view to put it beside. */
const isDropPossible = computed(() => {
  const isOneAtATime = split.isAlone && !split.isEnlarged
  const isTerminal = tabs.tabs.some(({ tabId }) => tabId === drag.dragged?.key)
  return isTerminal && !tabs.covered && !split.isNarrow && !isOneAtATime
})
const newPane = computed(() => split.boxes.panes.get(newPaneId))
</script>

<template>
  <div class="split-area">
    <div ref="area" class="measure" />
    <NewPane v-if="split.isChoosing && newPane" :style="areaStyle(newPane)" />
    <SplitLineHandle
      v-for="line in split.boxes.lines"
      :key="line.path.join()"
      :line="line"
      :area="area"
    />
    <TabDropZone v-if="isDropPossible" />
  </div>
</template>

<style scoped>
.split-area {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.measure {
  position: absolute;
  inset: 0 0 var(--session-bar);
}
</style>

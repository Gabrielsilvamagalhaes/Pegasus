<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabName } from '../../composables/tabs/useTabName'
import { areaStyle } from '../../services/tabs/areaStyle'
import { halfAt, placeAt } from '../../services/tabs/splitLayout'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabDragStore } from '../../stores/tabs/useTabDragStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { mostPanes } from '../../types/tabs/split'
import WindowIcon from '../icons/WindowIcon.vue'

/** Over the terminals while a tab is dragged: says where it would go. */

const { t } = useI18n()
const tabs = useTabStore()
const split = useSplitStore()
const drag = useTabDragStore()
const nameOf = useTabName()
const area = useTemplateRef<HTMLElement>('area')

const name = computed(() => {
  const tab = tabs.tabs.find(({ tabId }) => tabId === drag.dragged?.tabId)
  return tab ? nameOf(tab) : ''
})
/** What is under the pointer. The tab itself is no place to put it. */
const pointed = computed(() => {
  const whole = area.value?.getBoundingClientRect()
  if (!drag.dragged || !whole?.width || !whole.height) return null
  const { tabId, x, y } = drag.dragged
  const [across, along] = [(x - whole.left) / whole.width, (y - whole.top) / whole.height]
  const found = placeAt(split.boxes.panes, across, along)
  return found?.tabId === tabId ? null : found
})
const isFull = computed(
  () =>
    drag.dragged !== null &&
    pointed.value !== null &&
    !split.fits(drag.dragged.tabId, pointed.value.tabId),
)
const zone = computed(() => {
  const box = drag.place && split.boxes.panes.get(drag.place.tabId)
  return box && drag.place ? areaStyle(halfAt(box, drag.place.side)) : null
})
// Sync: the user can let go of the tab before the next update.
watch(
  pointed,
  (place) => {
    drag.place = isFull.value ? null : place
  },
  { flush: 'sync', immediate: true },
)
</script>

<template>
  <div class="drop-zone">
    <div ref="area" class="area" />
    <div v-if="zone" class="half" :style="zone">
      <p><span>{{ t('split.drop.here', { name }) }}</span></p>
    </div>
    <p v-if="isFull" class="full" role="status">{{ t('split.drop.full', { most: mostPanes }) }}</p>
  </div>
  <!-- Over the whole window: nothing under it takes the pointer, or a click at the end. -->
  <Teleport to="body">
    <div class="tab-drag">
      <div class="ghost" :style="{ left: `${drag.dragged?.x}px`, top: `${drag.dragged?.y}px` }">
        <WindowIcon name="terminal" />
        {{ name }}
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
/* Over what is over the terminals: see .overlays in SessionPanel.vue. */
.drop-zone {
  position: absolute;
  z-index: 13;
  inset: 0;
  pointer-events: none;
}

.area {
  position: absolute;
  inset: 0 0 var(--session-bar);
}

.half {
  position: absolute;
  padding: 6px;
}

.half p {
  display: grid;
  place-items: center;
  height: 100%;
  padding: 12px;
  border: 2px solid var(--you);
  border-radius: 10px;
  background: color-mix(in srgb, color-mix(in srgb, var(--you) 34%, var(--surface)) 84%, transparent);
  color: var(--text);
  font-size: 14px;
  font-weight: 600;
  text-align: center;
}

.full {
  position: absolute;
  top: calc((100% - var(--session-bar)) / 2);
  left: 50%;
  width: max-content;
  max-width: calc(100% - 32px);
  padding: 12px 18px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-raised);
  font-weight: 600;
  transform: translate(-50%, -50%);
}

.tab-drag {
  position: fixed;
  z-index: 60;
  inset: 0;
  cursor: grabbing;
  user-select: none;
}

.ghost {
  position: absolute;
  display: flex;
  gap: 10px;
  align-items: center;
  height: 36px;
  padding: 0 14px 0 11px;
  border: 1px solid var(--you);
  border-radius: 9px;
  background: var(--surface-selected);
  box-shadow: 0 8px 22px rgb(0 0 0 / 45%);
  font-weight: 600;
  white-space: nowrap;
  transform: translate(12px, 10px);
}

.ghost svg {
  color: var(--you);
}
</style>

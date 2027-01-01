<script setup lang="ts">
import { computed } from 'vue'
import { useTabName } from '../../composables/tabs/useTabName'
import { useViewName } from '../../composables/tabs/useViewName'
import { useTabDragStore } from '../../stores/tabs/useTabDragStore'
import { useTabListStore } from '../../stores/tabs/useTabListStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import WindowIcon from '../icons/WindowIcon.vue'
import ViewTabSymbol from './ViewTabSymbol.vue'

/** What follows the pointer while a tab is dragged: what would move if it were let go of. */

const tabs = useTabStore()
const list = useTabListStore()
const drag = useTabDragStore()
const nameOf = useTabName()
const viewNameOf = useViewName()

const entry = computed(() => (drag.dragged ? list.entries[list.indexOf(drag.dragged.key)] : null))
const view = computed(() => (entry.value?.kind === 'view' ? entry.value.view : null))
const name = computed(() => {
  const { dragged } = drag
  if (!dragged || !entry.value) return ''
  if (entry.value.kind === 'view') return viewNameOf(entry.value.view)
  // In the list a split moves whole. Over the terminals one tab does.
  const isWhole = drag.isOverSidebar && dragged.handle === 'row'
  const moving = isWhole ? entry.value.tabIds : [dragged.key]
  return moving
    .flatMap((tabId) => tabs.tabs.filter((tab) => tab.tabId === tabId).map(nameOf))
    .join(', ')
})
</script>

<template>
  <!-- Over the whole window: nothing under it takes the pointer, or a click at the end. -->
  <Teleport v-if="drag.dragged" to="body">
    <div class="tab-drag">
      <div class="ghost" :style="{ left: `${drag.dragged.x}px`, top: `${drag.dragged.y}px` }">
        <ViewTabSymbol v-if="view" :view="view" />
        <WindowIcon v-else name="terminal" />
        {{ name }}
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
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
  /* Liquid Glass has a see-through selected color, and the rows would show in the name. */
  background: linear-gradient(var(--surface-selected) 0 0) var(--solid-raised);
  box-shadow: 0 8px 22px rgb(0 0 0 / 45%);
  font-weight: 600;
  white-space: nowrap;
  transform: translate(12px, 10px);
}

.ghost svg {
  color: var(--you);
}
</style>

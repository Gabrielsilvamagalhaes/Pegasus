<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useListLanding } from '../../composables/tabs/useListLanding'
import { useTabDrag } from '../../composables/tabs/useTabDrag'
import { useViewClosing } from '../../composables/tabs/useViewClosing'
import { useTabDragStore } from '../../stores/tabs/useTabDragStore'
import { useTabListStore } from '../../stores/tabs/useTabListStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { ListKey } from '../../types/tabs/tabList'
import WindowIcon from '../icons/WindowIcon.vue'
import ConnectOtherTabs from '../lasttabs/ConnectOtherTabs.vue'
import TabDragGhost from './TabDragGhost.vue'
import TabGroup from './TabGroup.vue'
import TabMenu from './TabMenu.vue'
import { type TabExtension, tabDecorationEntries } from './tabExtensions'
import ViewTabItem from './ViewTabItem.vue'

withDefaults(defineProps<{ decorations?: readonly TabExtension[] }>(), {
  decorations: () => tabDecorationEntries,
})

const { t } = useI18n()
const store = useTabStore()
const list = useTabListStore()
const drag = useTabDragStore()
const onTabHold = useTabDrag('row')
useListLanding(useTemplateRef<HTMLElement>('rows'))
const closeView = useViewClosing()

const menu = ref<{ listKey: ListKey; x: number; y: number } | null>(null)
function onTabMenu(listKey: ListKey, { clientX: x, clientY: y }: MouseEvent): void {
  menu.value = { listKey, x, y }
}

const movingIndex = computed(() =>
  drag.dragged?.handle === 'row' ? list.indexOf(drag.dragged.key) : -1,
)
/** A line says where the dragged tab lands: before an entry, or after the last one. */
function lookOf(index: number) {
  const isLast = index === list.entries.length - 1
  return {
    moving: index === movingIndex.value,
    'lands-before': drag.landing === index,
    'lands-after': isLast && drag.landing === list.entries.length,
  }
}
</script>

<template>
  <section class="tabs">
    <div class="heading">
      <h2>{{ t('tabs.bar.heading') }}</h2>
      <button
        type="button"
        class="icon"
        name="new-tab"
        :aria-label="t('tabs.bar.new')"
        :title="t('tabs.bar.new')"
        @click="store.showNewConnection()"
      >
        <WindowIcon name="plus" :size="17" />
      </button>
    </div>
    <p v-if="!list.entries.length">{{ t('tabs.bar.empty') }}</p>
    <div v-else ref="rows" class="list" data-glass-rows=".tab" role="tablist" aria-orientation="vertical" :aria-label="t('tabs.bar.title')">
      <div
        v-for="(entry, index) in list.entries"
        :key="entry.key"
        class="entry"
        :class="lookOf(index)"
        role="presentation"
      >
        <TabGroup
          v-if="entry.kind === 'terminals'"
          :tab-ids="entry.tabIds"
          :decorations="decorations"
          @menu="onTabMenu"
        />
        <ViewTabItem
          v-else
          :view="entry.view"
          :active="entry.key === store.activeViewId"
          @pointerdown="onTabHold($event, entry.key)"
          @contextmenu.prevent="onTabMenu(entry.key, $event)"
          @activate="store.showView(entry.key)"
          @close="closeView(entry.key)"
        />
      </div>
    </div>
    <ConnectOtherTabs />
    <TabMenu v-if="menu" v-bind="menu" @close="menu = null" />
    <TabDragGhost />
  </section>
</template>

<style scoped>
.tabs {
  display: grid;
  flex: none;
  gap: 4px;
}

.heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 4px 0 12px;
}

h2 {
  color: var(--text-muted);
  font-size: 13px;
}

p {
  padding: 0 12px 6px;
  color: var(--text-muted);
}

/* The hosts under it stay in reach, however many tabs there are. */
.list {
  display: grid;
  gap: 2px;
  max-height: 45vh;
  /* For the line over the first row and under the last. */
  padding: 2px 0;
  overflow-y: auto;
}

.entry {
  position: relative;
  min-width: 0;
}

.moving {
  opacity: 0.45;
}

.lands-before::before,
.lands-after::after {
  position: absolute;
  z-index: 2;
  right: 4px;
  left: 4px;
  height: 2px;
  border-radius: 1px;
  background: var(--you);
  content: "";
}

.lands-before::before {
  top: -2px;
}

.lands-after::after {
  bottom: -2px;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabClosing } from '../../composables/files/useTabClosing'
import { useTabDrag } from '../../composables/tabs/useTabDrag'
import { useTabName } from '../../composables/tabs/useTabName'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { newPaneId } from '../../types/tabs/split'
import type { TabId } from '../../types/tabs/tab'
import WindowIcon from '../icons/WindowIcon.vue'
import TabItem from './TabItem.vue'
import TabRow from './TabRow.vue'
import type { TabExtension } from './tabExtensions'

/** The tabs that show together, in one frame. A tab by itself has none. */
const props = defineProps<{ tabIds: readonly TabId[]; decorations: readonly TabExtension[] }>()
const emit = defineEmits<{ menu: [tabId: TabId, event: MouseEvent] }>()

const { t } = useI18n()
const store = useTabStore()
const split = useSplitStore()
const closeTab = useTabClosing(injectRequired(terminalServiceKey))
const onTabHold = useTabDrag('row')
const nameOf = useTabName()
const tabs = computed(() =>
  props.tabIds.flatMap((tabId) => store.tabs.filter((tab) => tab.tabId === tabId)),
)
const isTogether = computed(() => props.tabIds.length > 1)
const label = computed(() =>
  isTogether.value ? t('split.group', { names: tabs.value.map(nameOf).join(', ') }) : undefined,
)
const isInFront = (tabId: TabId) =>
  tabId === store.activeTabId && !store.activeViewId && !split.isChoosing
</script>

<template>
  <div class="group" :class="{ together: isTogether }" :role="isTogether ? 'group' : 'presentation'" :aria-label="label">
    <TabItem
      v-for="tab in tabs"
      :key="tab.tabId"
      :tab="tab"
      :active="isInFront(tab.tabId)"
      :decorations="decorations"
      @pointerdown="onTabHold($event, tab.tabId)"
      @contextmenu.prevent="emit('menu', tab.tabId, $event)"
      @activate="store.activate(tab.tabId)"
      @close="closeTab(tab.tabId)"
    />
    <TabRow
      v-if="tabIds.includes(newPaneId)"
      :title="t('split.newPane.title')"
      active
      @close="split.cancelNewPane()"
    >
      <template #detail><span class="detail">{{ t('split.newPane.detail') }}</span></template>
      <WindowIcon name="plus" class="symbol" :size="18" />
    </TabRow>
  </div>
</template>

<style scoped>
.group {
  display: grid;
  gap: 2px;
}

.together {
  margin: 2px 0;
  padding: 3px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: color-mix(in srgb, var(--surface-raised) 60%, var(--surface));
}

.symbol {
  order: -1;
  color: var(--you);
}

.detail {
  overflow: hidden;
  color: var(--text-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

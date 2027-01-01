<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabDrag } from '../../composables/tabs/useTabDrag'
import { useTabName } from '../../composables/tabs/useTabName'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import TabControlSymbol from '../agenttab/TabControlSymbol.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import PaneHeading from './PaneHeading.vue'
import TabDetail from './TabDetail.vue'

/** The name over a terminal that has others beside it. It is dragged to another place. */
const props = defineProps<{ tab: SessionTab; focused: boolean }>()

const { t } = useI18n()
const tabs = useTabStore()
const split = useSplitStore()
const onTabHold = useTabDrag('heading')
const nameOf = useTabName()
const name = computed(() => nameOf(props.tab))
</script>

<template>
  <!-- The press takes no focus, which stays in a terminal. -->
  <PaneHeading
    class="terminal-heading"
    :name="name"
    :focused="focused"
    :title="t('split.heading.drag')"
    @mousedown.prevent
    @pointerdown="onTabHold($event, tab.tabId)"
    @click="tabs.activate(tab.tabId)"
  >
    <template #mark>
      <!-- Keyed, as in AgentTabMark.vue. -->
      <TabControlSymbol :key="tab.sessionId" :session-id="tab.sessionId" :opener="tab.opener" />
    </template>
    <template #detail><TabDetail :tab="tab" /></template>
    <button
      type="button"
      class="icon"
      name="enlarge-terminal"
      :aria-label="t('split.heading.enlarge', { name })"
      :title="t('split.heading.enlarge', { name })"
      @click.stop="split.enlarge(tab.tabId)"
    >
      <WindowIcon name="enlarge" :size="14" />
    </button>
    <button
      type="button"
      class="icon"
      name="take-out"
      :aria-label="t('split.heading.takeOut', { name })"
      :title="t('split.heading.takeOut', { name })"
      @click.stop="split.takeOut(tab.tabId)"
    >
      <WindowIcon name="takeOut" :size="14" />
    </button>
  </PaneHeading>
</template>

<style scoped>
.terminal-heading {
  cursor: grab;
}
</style>

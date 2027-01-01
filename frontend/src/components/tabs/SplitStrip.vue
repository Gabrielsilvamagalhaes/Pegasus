<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabName } from '../../composables/tabs/useTabName'
import { tabsIn } from '../../services/tabs/splitLayout'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { newPaneId } from '../../types/tabs/split'
import ApprovalMark from '../approval/ApprovalMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** The names of the terminals of a split while only one of them is on screen. */

const { t } = useI18n()
const tabs = useTabStore()
const split = useSplitStore()
const shortcuts = useShortcutStore()
const nameOf = useTabName()
const members = computed(() => {
  const shown = split.shown ? tabsIn(split.shown) : []
  return shown.flatMap((tabId) => tabs.tabs.filter((tab) => tab.tabId === tabId))
})
const canShowAll = computed(() => split.isEnlarged && !split.isNarrow)
const showAllTitle = computed(() => {
  const [keys] = shortcuts.bindings.enlarge
  return keys ? t('split.showAllKeys', { keys }) : t('split.showAll')
})
</script>

<template>
  <div class="strip">
    <div class="names" role="tablist" :aria-label="t('split.strip')">
      <button
        v-for="tab in members"
        :key="tab.tabId"
        type="button"
        class="quiet small"
        role="tab"
        name="show-terminal"
        :aria-selected="split.isVisible(tab.tabId)"
        @click="tabs.activate(tab.tabId)"
      >
        {{ nameOf(tab) }}
        <ApprovalMark :tab="tab" />
      </button>
      <button
        v-if="split.isChoosing"
        type="button"
        class="quiet small"
        role="tab"
        :aria-selected="split.isVisible(newPaneId)"
      >
        {{ t('split.newPane.title') }}
      </button>
    </div>
    <button
      v-if="canShowAll"
      type="button"
      class="quiet small"
      name="show-all"
      :title="showAllTitle"
      @mousedown.prevent
      @click="split.toggleEnlarged()"
    >
      <WindowIcon name="shrink" :size="14" />
      {{ t('split.showAll') }}
    </button>
  </div>
</template>

<style scoped>
.strip {
  position: absolute;
  z-index: 1;
  top: 0;
  right: 0;
  left: 0;
  display: flex;
  gap: 4px;
  align-items: center;
  height: var(--split-strip);
  padding: 4px 6px;
  border-bottom: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface-raised) 60%, var(--surface));
}

.names {
  display: flex;
  flex: 1;
  gap: 2px;
  min-width: 0;
  overflow-x: auto;
}

button {
  display: flex;
  flex: none;
  gap: 8px;
  align-items: center;
  font-size: 13px;
}

[role="tab"] {
  color: var(--text-muted);
}

[aria-selected="true"] {
  background: var(--surface-selected);
  color: var(--text);
}
</style>

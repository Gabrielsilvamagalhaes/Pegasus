<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useViewClosing } from '../../composables/tabs/useViewClosing'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import WindowIcon from '../icons/WindowIcon.vue'
import ConnectOtherTabs from '../lasttabs/ConnectOtherTabs.vue'
import TabGroup from './TabGroup.vue'
import { type TabExtension, tabDecorationEntries } from './tabExtensions'
import ViewTabItem from './ViewTabItem.vue'

withDefaults(defineProps<{ decorations?: readonly TabExtension[] }>(), {
  decorations: () => tabDecorationEntries,
})

const { t } = useI18n()
const store = useTabStore()
const split = useSplitStore()
const viewTabs = useViewTabStore()
const closeView = useViewClosing()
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
    <p v-if="!store.tabs.length && !viewTabs.views.length">{{ t('tabs.bar.empty') }}</p>
    <div v-else class="list" data-glass-rows=".tab" role="tablist" aria-orientation="vertical" :aria-label="t('tabs.bar.title')">
      <TabGroup
        v-for="tabIds in split.groups"
        :key="tabIds[0]"
        :tab-ids="tabIds"
        :decorations="decorations"
      />
      <ViewTabItem
        v-for="view in viewTabs.views"
        :key="view.viewId"
        :view="view"
        :active="view.viewId === store.activeViewId"
        @activate="store.showView(view.viewId)"
        @close="closeView(view.viewId)"
      />
    </div>
    <ConnectOtherTabs />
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
  overflow-y: auto;
}
</style>

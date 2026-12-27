<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import TabItem from './TabItem.vue'
import { type TabExtension, tabDecorationEntries } from './tabExtensions'

withDefaults(defineProps<{ decorations?: readonly TabExtension[] }>(), {
  decorations: () => tabDecorationEntries,
})

const { t } = useI18n()
const service = injectRequired(terminalServiceKey)
const store = useTabStore()
</script>

<template>
  <div v-if="store.tabs.length" class="tabs" role="tablist" :aria-label="t('tabs.bar.title')">
    <TabItem
      v-for="tab in store.tabs"
      :key="tab.tabId"
      :tab="tab"
      :active="tab.tabId === store.activeTabId"
      :decorations="decorations"
      @activate="store.activate(tab.tabId)"
      @close="store.close(service, tab.tabId)"
    />
    <button
      type="button"
      name="new-tab"
      :aria-label="t('tabs.bar.new')"
      @click="store.showNewConnection()"
    >
      {{ t('tabs.bar.newSymbol') }}
    </button>
  </div>
</template>

<style scoped>
.tabs {
  display: flex;
  border-bottom: 1px solid var(--border);
  overflow-x: auto;
}

button {
  padding: 5px 12px;
  border: 0;
  background: transparent;
}
</style>

<script setup lang="ts">
import { useOpenSessionTab } from '../../composables/tabs/useOpenSessionTab'
import { useSessionSync } from '../../composables/tabs/useSessionSync'
import { useTerminalConnection } from '../../composables/terminal/useTerminalConnection'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import SessionPanel from '../tabs/SessionPanel.vue'
import { type TabExtension, tabOverlayEntries } from '../tabs/tabExtensions'
import ConnectForm from './ConnectForm.vue'

withDefaults(defineProps<{ overlays?: readonly TabExtension[] }>(), {
  overlays: () => tabOverlayEntries,
})

const service = injectRequired(terminalServiceKey)
const store = useTabStore()
const { connecting, failure, connect } = useTerminalConnection(useOpenSessionTab(service))
useSessionSync(service)
</script>

<template>
  <div class="workspace" :inert="store.covered">
    <!-- Keyed by session: a tab that takes a new session draws a new terminal. -->
    <SessionPanel
      v-for="tab in store.tabs"
      :key="tab.sessionId"
      :tab="tab"
      :active="tab.tabId === store.activeTabId"
      :overlays="overlays"
    />
    <ConnectForm
      v-if="!store.activeTab"
      :connecting="connecting"
      :failure="failure"
      @connect="connect"
    />
  </div>
</template>

<style scoped>
.workspace {
  position: relative;
  height: 100%;
}
</style>

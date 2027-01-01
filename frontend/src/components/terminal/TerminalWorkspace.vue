<script setup lang="ts">
import { useTemplateRef, watch } from 'vue'
import { useWindowReconnect } from '../../composables/reconnect/useWindowReconnect'
import { useShownTab } from '../../composables/share/useShownTab'
import { useNarrowArea } from '../../composables/tabs/useNarrowArea'
import { useNewPaneLayer } from '../../composables/tabs/useNewPaneLayer'
import { useOpenSessionTab } from '../../composables/tabs/useOpenSessionTab'
import { useSessionSync } from '../../composables/tabs/useSessionSync'
import { useTerminalConnection } from '../../composables/terminal/useTerminalConnection'
import { isFieldInUse } from '../../services/credentials/fieldInUse'
import { injectRequired } from '../../services/injectRequired'
import { shareServiceKey } from '../../services/share/shareService'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import SessionPanel from '../tabs/SessionPanel.vue'
import SplitArea from '../tabs/SplitArea.vue'
import SplitStrip from '../tabs/SplitStrip.vue'
import { type TabExtension, tabOverlayEntries } from '../tabs/tabExtensions'
import ConnectForm from './ConnectForm.vue'

withDefaults(defineProps<{ overlays?: readonly TabExtension[] }>(), {
  overlays: () => tabOverlayEntries,
})

const service = injectRequired(terminalServiceKey)
const store = useTabStore()
const split = useSplitStore()
const { connecting, failure, connect } = useTerminalConnection(useOpenSessionTab(service))
useSessionSync(service)
useWindowReconnect(service)
useShownTab(injectRequired(shareServiceKey))

const isPaneCovered = useNewPaneLayer()
useNarrowArea(useTemplateRef<HTMLElement>('workspace'))

const form = useTemplateRef<InstanceType<typeof ConnectForm>>('form')
// Only when the user asked for this screen. It also takes the place of a tab that the
// agent closed, and what the user was typing there must not go on in a field (issue #12).
watch(
  () => store.selections,
  () => {
    if (!store.activeTab && !store.activeViewId && !isFieldInUse()) form.value?.focus()
  },
  { flush: 'post' },
)
</script>

<template>
  <div
    ref="workspace"
    class="workspace"
    :class="{ 'in-view': isPaneCovered }"
    :inert="store.covered"
  >
    <SplitStrip v-if="split.isAlone" />
    <!-- Keyed by session: a tab that takes a new session draws a new terminal, unless the
         connection came back by itself. -->
    <SessionPanel
      v-for="tab in store.tabs"
      :key="tab.resumed?.drawnFor ?? tab.sessionId"
      :tab="tab"
      :active="tab.tabId === store.activeTabId"
      :overlays="overlays"
    />
    <SplitArea v-if="store.activeTab" :class="{ 'under-strip': split.isAlone }" />
    <ConnectForm
      v-if="!store.activeTab"
      ref="form"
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

.under-strip {
  top: var(--split-strip);
}
</style>

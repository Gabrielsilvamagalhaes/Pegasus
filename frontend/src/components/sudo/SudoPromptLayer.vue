<script setup lang="ts">
import { computed, inject } from 'vue'
import { useTopModalDialog } from '../../composables/panic/useTopModalDialog'
import { sudoServiceKey } from '../../services/sudo/sudoService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import SudoPromptBanner from './SudoPromptBanner.vue'

const props = defineProps<{ tab: SessionTab }>()

// Optional: a window built without the service shows no banner and still works.
const service = inject(sudoServiceKey, null)
const tabs = useTabStore()
const dialog = useTopModalDialog()
const isShown = computed(
  () => tabs.activeTabId === props.tab.tabId && !tabs.covered && !dialog.value,
)
</script>

<template>
  <!-- Keyed: the prompt of the last session of the tab is not one of this one. -->
  <SudoPromptBanner
    v-if="service && tab.opener === 'agent' && !tab.endReason"
    :key="tab.sessionId"
    :tab="tab"
    :service="service"
    :shown="isShown"
  />
</template>

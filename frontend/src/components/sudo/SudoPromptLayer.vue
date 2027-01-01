<script setup lang="ts">
import { computed, inject } from 'vue'
import { useTopModalDialog } from '../../composables/panic/useTopModalDialog'
import { useSharedTab } from '../../composables/share/useSharedTab'
import { injectRequired } from '../../services/injectRequired'
import { sudoServiceKey } from '../../services/sudo/sudoService'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import SudoPromptBanner from './SudoPromptBanner.vue'

const props = defineProps<{ tab: SessionTab }>()

// Optional: a window built without the service shows no banner and still works.
const service = inject(sudoServiceKey, null)
const tabs = useTabStore()
const split = useSplitStore()
// The agent runs commands in a tab of the user too, while they share it (issue #22).
const isShared = useSharedTab(injectRequired(takeoverServiceKey), () => props.tab)
const hasAgent = computed(
  () => isShared.value || (props.tab.opener === 'agent' && !props.tab.endReason),
)
const dialog = useTopModalDialog()
const isShown = computed(
  () => split.isVisible(props.tab.tabId) && !tabs.covered && !dialog.value,
)
</script>

<template>
  <!-- Keyed: the prompt of the last session of the tab is not one of this one. -->
  <SudoPromptBanner
    v-if="service && hasAgent"
    :key="tab.sessionId"
    :tab="tab"
    :service="service"
    :shown="isShown"
  />
</template>

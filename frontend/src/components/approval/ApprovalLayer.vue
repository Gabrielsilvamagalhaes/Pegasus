<script setup lang="ts">
import { computed } from 'vue'
import { useTabApprovals } from '../../composables/approval/useTabApprovals'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { injectRequired } from '../../services/injectRequired'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import ApprovalPrompt from './ApprovalPrompt.vue'

const props = defineProps<{ tab: SessionTab }>()

const service = injectRequired(approvalServiceKey)
const waiting = useTabApprovals(service, () => props.tab.sessionId)
const tabs = useTabStore()
const isShown = computed(() => tabs.activeTabId === props.tab.tabId && !tabs.covered)
// Nothing can run in a session that ended.
const request = computed(() => (props.tab.endReason ? null : (waiting.value[0] ?? null)))
</script>

<template>
  <!-- Keyed: a button focused for one request must not answer the next one. -->
  <ApprovalPrompt v-if="request" :key="request.id" :request="request" :service="service" :shown="isShown" />
</template>

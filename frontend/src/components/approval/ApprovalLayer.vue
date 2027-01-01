<script setup lang="ts">
import { computed } from 'vue'
import { useApprovalAnswer } from '../../composables/approval/useApprovalAnswer'
import { useTabApprovals } from '../../composables/approval/useTabApprovals'
import { useTopModalDialog } from '../../composables/panic/useTopModalDialog'
import { useTerminalControl } from '../../composables/takeover/useTerminalControl'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { injectRequired } from '../../services/injectRequired'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import ApprovalLateFailure from './ApprovalLateFailure.vue'
import ApprovalPrompt from './ApprovalPrompt.vue'

const props = defineProps<{ tab: SessionTab }>()

const service = injectRequired(approvalServiceKey)
const waiting = useTabApprovals(service, () => props.tab)
const tabs = useTabStore()
const split = useSplitStore()
const dialog = useTopModalDialog()
const isShown = computed(
  () => split.isVisible(props.tab.tabId) && !tabs.covered && !dialog.value,
)
const request = computed(() => waiting.value[0] ?? null)
const control = useTerminalControl(injectRequired(takeoverServiceKey), props.tab.sessionId)
const blocked = computed(() => (request.value?.returnsTerminal ? control.value.blocked : ''))
const { answering, failure, lateFailure, approveOnce, alwaysAllow, deny, dismissLateFailure } =
  useApprovalAnswer(service, () => request.value?.id ?? null)
</script>

<template>
  <ApprovalLateFailure v-if="lateFailure" :failure="lateFailure" @dismiss="dismissLateFailure" />
  <!-- Keyed: a button focused for one request must not answer the next one. -->
  <ApprovalPrompt
    v-if="request"
    :key="request.id"
    :request="request"
    :host-name="tab.label"
    :shown="isShown"
    :place="JSON.stringify(split.boxOf(tab.tabId))"
    :answering="answering"
    :failure="failure"
    :blocked="blocked"
    @approve="approveOnce"
    @always="alwaysAllow"
    @deny="deny"
  />
</template>

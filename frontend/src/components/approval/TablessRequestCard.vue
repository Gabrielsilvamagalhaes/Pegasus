<script setup lang="ts">
import { useApprovalAnswer } from '../../composables/approval/useApprovalAnswer'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { ApprovalRequest } from '../../types/approval/approval'
import ApprovalPrompt from './ApprovalPrompt.vue'

/** A request that no terminal shows, such as a query of an agent outside of the chat. */
const props = defineProps<{ request: ApprovalRequest; service: ApprovalService }>()

const { answering, failure, approveOnce, alwaysAllow, deny } = useApprovalAnswer(
  props.service,
  () => props.request.id,
)
</script>

<template>
  <div class="tabless" :data-request="request.id">
    <ApprovalPrompt
      :request="request"
      :host-name="request.database?.place ?? ''"
      :shown="true"
      :answering="answering"
      :failure="failure"
      blocked=""
      @approve="approveOnce"
      @always="alwaysAllow"
      @deny="deny"
    />
  </div>
</template>

<style scoped>
.tabless {
  position: relative;
  min-width: 0;
}

/* One of a list here, and not the end of a terminal. */
.tabless > :deep(.approval) {
  position: static;
  max-height: none;
  border: 1px solid var(--agent);
  border-radius: 10px;
}
</style>

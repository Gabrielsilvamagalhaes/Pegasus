<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import ApprovalTimeoutChoice from '../../components/approval/ApprovalTimeoutChoice.vue'
import TablessRequestCard from '../../components/approval/TablessRequestCard.vue'
import WaitingRequestCard from '../../components/approval/WaitingRequestCard.vue'
import ViewFrame from '../../components/tabs/ViewFrame.vue'
import { useWaitingRequests } from '../../composables/approval/useWaitingRequests'
import type { ApprovalService } from '../../services/approval/approvalService'
import { useTabStore } from '../../stores/tabs/useTabStore'

/**
 * What the agent waits for. A request is answered in the terminal it is about, and here only
 * when there is none.
 */
const props = defineProps<{ service: ApprovalService }>()

const { t } = useI18n()
const tabs = useTabStore()
const waiting = useWaitingRequests(props.service)
</script>

<template>
  <ViewFrame
    :title="t('activity.approvals.title')"
    :detail="t('activity.approvals.detail', waiting.length)"
  >
    <div class="requests">
      <p v-if="!waiting.length" class="empty">{{ t('approval.overview.empty') }}</p>
      <template v-for="{ request, tab } in waiting" :key="request.id">
        <WaitingRequestCard
          v-if="tab"
          :request="request"
          :tab="tab"
          @show="tabs.activate(tab.tabId)"
        />
        <TablessRequestCard v-else :request="request" :service="service" />
      </template>
      <ApprovalTimeoutChoice class="timeout" :service="service" />
    </div>
  </ViewFrame>
</template>

<style scoped>
.requests {
  display: grid;
  gap: 14px;
  max-width: 860px;
}

.empty {
  padding: 12px 0;
  color: var(--text-muted);
}

.timeout {
  padding-top: 14px;
  border-top: 1px solid var(--surface-selected);
}
</style>

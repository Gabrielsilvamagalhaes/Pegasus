<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWaitingApprovals } from '../../composables/approval/useWaitingApprovals'
import type { ApprovalService } from '../../services/approval/approvalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { usePanelStore } from '../../stores/window/usePanelStore'
import ApprovalTimeoutChoice from './ApprovalTimeoutChoice.vue'

const props = defineProps<{ service: ApprovalService }>()

const { t } = useI18n()
const store = useTabStore()
const requests = useWaitingApprovals(props.service)
const panels = usePanelStore()
const isOpen = computed(() => panels.headerPanel === 'approvals')
/** The tabs where the agent waits, in the order of the tab bar. */
const waitingTabs = computed(() =>
  store.tabs.filter(
    ({ sessionId, endReason }) =>
      !endReason && requests.value.some((request) => request.sessionId === sessionId),
  ),
)
</script>

<template>
  <!-- It only leads to the tab: a request is answered where its command is shown. -->
  <button
    type="button"
    class="quiet"
    name="toggle-approvals"
    :class="{ waiting: waitingTabs.length }"
    :aria-expanded="isOpen"
    @click="panels.toggleHeaderPanel('approvals')"
  >
    <template v-if="waitingTabs.length">
      <span class="dot" />
      <span>
        <span class="long">{{ t('approval.overview.title') }}: </span>{{
          t('approval.overview.waiting', { count: waitingTabs.length })
        }}
      </span>
    </template>
    <template v-else>{{ t('approval.overview.title') }}</template>
  </button>
  <section v-if="isOpen" class="approvals header-panel" :aria-label="t('approval.overview.title')">
    <p v-if="!waitingTabs.length">{{ t('approval.overview.empty') }}</p>
    <ul v-else>
      <li v-for="tab in waitingTabs" :key="tab.tabId">
        <button type="button" name="show-approval" @click="store.activate(tab.tabId)">
          {{ t('approval.overview.show', { name: tab.label || t('tabs.bar.target', { ...tab }) }) }}
        </button>
      </li>
    </ul>
    <ApprovalTimeoutChoice :service="service" />
  </section>
</template>

<style scoped>
.approvals {
  display: grid;
  gap: 12px;
}

ul {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 0;
  list-style: none;
}

button[name='toggle-approvals'] {
  min-height: 32px;
  padding: 0 10px;
}

.waiting {
  background: var(--surface-selected);
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--agent);
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  .long {
    display: none;
  }
}
</style>

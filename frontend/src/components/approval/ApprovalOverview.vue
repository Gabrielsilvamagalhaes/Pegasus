<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWaitingApprovals } from '../../composables/approval/useWaitingApprovals'
import type { ApprovalService } from '../../services/approval/approvalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import ApprovalTimeoutChoice from './ApprovalTimeoutChoice.vue'

const props = defineProps<{ service: ApprovalService }>()

const { t } = useI18n()
const store = useTabStore()
const requests = useWaitingApprovals(props.service)
const isOpen = ref(false)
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
  <button type="button" name="toggle-approvals" :aria-expanded="isOpen" @click="isOpen = !isOpen">
    {{ t('approval.overview.button', { count: waitingTabs.length }, waitingTabs.length) }}
  </button>
  <section v-if="isOpen" class="approvals" :aria-label="t('approval.overview.title')">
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
/* It takes room of its own instead of covering a question to the user. */
.approvals {
  display: grid;
  gap: 8px;
  max-height: 45vh;
  padding: 8px 12px;
  overflow-y: auto;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

p,
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}

ul {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

button {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

button[name='toggle-approvals'] {
  margin: 4px 12px;
}
</style>

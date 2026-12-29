<script setup lang="ts">
import { inject } from 'vue'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { updateServiceKey } from '../../services/update/updateService'
import ApprovalNoticesChoice from '../approval/ApprovalNoticesChoice.vue'
import TerminalPreferenceFields from '../terminal/TerminalPreferenceFields.vue'
import UpdatePreferences from '../update/UpdatePreferences.vue'

/** Everything here counts as soon as it is changed: there is nothing to save. */
// Optional: a window built without a service leaves its part out.
const approvals = inject(approvalServiceKey, null)
const updates = inject(updateServiceKey, null)
</script>

<template>
  <div class="preferences">
    <TerminalPreferenceFields />
    <ApprovalNoticesChoice v-if="approvals" :service="approvals" />
    <UpdatePreferences v-if="updates" :service="updates" />
  </div>
</template>

<style scoped>
.preferences {
  display: grid;
  gap: 20px;
}

.preferences > :deep(section) {
  display: grid;
  gap: 14px;
}

.preferences > :deep(section + section) {
  padding-top: 20px;
  border-top: 1px solid var(--border);
}
</style>

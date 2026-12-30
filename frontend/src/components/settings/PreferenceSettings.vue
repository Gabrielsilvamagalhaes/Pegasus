<script setup lang="ts">
import { inject } from 'vue'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { dictationServiceKey } from '../../services/dictation/dictationService'
import { trayServiceKey } from '../../services/tray/trayService'
import { updateServiceKey } from '../../services/update/updateService'
import ApprovalNoticesChoice from '../approval/ApprovalNoticesChoice.vue'
import DictationSettings from '../dictation/DictationSettings.vue'
import TerminalPreferenceFields from '../terminal/TerminalPreferenceFields.vue'
import WindowClosingChoice from '../tray/WindowClosingChoice.vue'
import UpdatePreferences from '../update/UpdatePreferences.vue'

/** Everything here counts as soon as it is changed: there is nothing to save. */
// Optional: a window built without a service leaves its part out.
const approvals = inject(approvalServiceKey, null)
const tray = inject(trayServiceKey, null)
const updates = inject(updateServiceKey, null)
const dictation = inject(dictationServiceKey, null)
</script>

<template>
  <div class="preferences">
    <WindowClosingChoice v-if="tray" :service="tray" />
    <DictationSettings v-if="dictation" :service="dictation" />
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

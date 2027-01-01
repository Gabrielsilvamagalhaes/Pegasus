<script setup lang="ts">
import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { chatOutcomeServiceKey } from '../../services/chatoutcome/chatOutcomeService'
import { serverAlertServiceKey } from '../../services/serveralert/serverAlertService'
import NoticeChoice from './NoticeChoice.vue'

/** What the desktop tells of. Optional: a window without a service leaves its part out. */
const approvals = inject(approvalServiceKey, null)
const serverAlerts = inject(serverAlertServiceKey, null)
const chatOutcomes = inject(chatOutcomeServiceKey, null)

const { t } = useI18n()
</script>

<template>
  <section v-if="approvals || serverAlerts || chatOutcomes">
    <h2>{{ t('settings.notifications') }}</h2>
    <NoticeChoice
      v-if="approvals"
      :service="approvals"
      name="approval-notices"
      :label="t('approval.notices.label')"
    />
    <NoticeChoice
      v-if="serverAlerts"
      :service="serverAlerts"
      name="server-alert-notices"
      :label="t('serveralert.notices')"
    />
    <NoticeChoice
      v-if="chatOutcomes"
      :service="chatOutcomes"
      name="chat-notices"
      :label="t('chatoutcome.notices')"
    />
  </section>
</template>

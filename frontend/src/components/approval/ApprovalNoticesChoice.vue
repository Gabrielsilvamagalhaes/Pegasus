<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useApprovalNotices } from '../../composables/approval/useApprovalNotices'
import { useFailureText } from '../../composables/useFailureText'
import type { ApprovalService } from '../../services/approval/approvalService'
import SettingSwitch from '../settings/SettingSwitch.vue'

const props = defineProps<{ service: ApprovalService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { isEnabled, failure, choose } = useApprovalNotices(props.service)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <section>
    <h2>{{ t('settings.notifications') }}</h2>
    <SettingSwitch
      v-if="isEnabled !== null"
      name="approval-notices"
      :label="t('approval.notices.label')"
      :checked="isEnabled"
      @change="choose"
    />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </section>
</template>

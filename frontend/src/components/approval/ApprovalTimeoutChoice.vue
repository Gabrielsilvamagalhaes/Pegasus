<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useApprovalTimeout } from '../../composables/approval/useApprovalTimeout'
import { useFailureText } from '../../composables/useFailureText'
import type { ApprovalService } from '../../services/approval/approvalService'
import { noTimeout } from '../../types/approval/approval'
import DropdownField from '../dropdown/DropdownField.vue'

const props = defineProps<{ service: ApprovalService }>()

const usualMinutes = [1, 2, 5, 10, 15, 30, 60]

const { t } = useI18n()
const textOf = useFailureText()
const { timeout, failure, choose } = useApprovalTimeout(props.service)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const choices = computed(() => {
  if (!timeout.value) return []
  const { minutes, min, max } = timeout.value
  const offered = usualMinutes.filter((usual) => usual >= min && usual <= max)
  const limits = [...offered, minutes].filter((choice) => choice !== noTimeout)
  const sorted = [...new Set(limits)].sort((a, b) => a - b)
  return [...sorted, noTimeout].map((value) => ({ value, text: nameOf(value) }))
})
const nameOf = (minutes: number) =>
  minutes === noTimeout
    ? t('approval.timeout.never')
    : t('approval.timeout.minutes', { minutes }, minutes)
</script>

<template>
  <div>
    <div v-if="timeout" class="choice">
      {{ t('approval.timeout.label') }}
      <DropdownField
        name="approval-timeout"
        :label="t('approval.timeout.label')"
        :options="choices"
        :value="timeout.minutes"
        @choose="choose"
      />
    </div>
    <p>{{ t('approval.timeout.hint') }}</p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </div>
</template>

<style scoped>
.choice {
  display: flex;
  gap: 8px;
  align-items: center;
}

p {
  color: var(--text-muted);
  margin: 4px 0 0;
}
</style>

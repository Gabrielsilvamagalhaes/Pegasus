<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useApprovalTimeout } from '../../composables/approval/useApprovalTimeout'
import { useFailureText } from '../../composables/useFailureText'
import type { ApprovalService } from '../../services/approval/approvalService'
import { noTimeout } from '../../types/approval/approval'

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
  return [...[...new Set(limits)].sort((a, b) => a - b), noTimeout]
})
const nameOf = (minutes: number) =>
  minutes === noTimeout
    ? t('approval.timeout.never')
    : t('approval.timeout.minutes', { minutes }, minutes)

async function onTimeoutChange({ target }: Event): Promise<void> {
  if (!(target instanceof HTMLSelectElement)) return
  await choose(Number(target.value))
  // The element changed by itself, and a change that failed did not.
  target.value = String(timeout.value?.minutes)
}
</script>

<template>
  <div>
    <label v-if="timeout">
      {{ t('approval.timeout.label') }}
      <select name="approval-timeout" :value="timeout.minutes" @change="onTimeoutChange">
        <option v-for="minutes in choices" :key="minutes" :value="minutes">
          {{ nameOf(minutes) }}
        </option>
      </select>
    </label>
    <p>{{ t('approval.timeout.hint') }}</p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </div>
</template>

<style scoped>
label {
  display: flex;
  gap: 8px;
  align-items: center;
}

p {
  color: var(--text-muted);
  margin: 4px 0 0;
}
</style>

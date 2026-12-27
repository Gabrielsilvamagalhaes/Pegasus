<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useApprovalTimeout } from '../../composables/approval/useApprovalTimeout'
import { useFailureText } from '../../composables/useFailureText'
import type { ApprovalService } from '../../services/approval/approvalService'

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
  return [...new Set([...offered, minutes])].sort((a, b) => a - b)
})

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
          {{ t('approval.timeout.minutes', { minutes }, minutes) }}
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

select {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: inherit;
}

p {
  margin: 4px 0 0;
  color: var(--text-muted);
}

.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
}
</style>

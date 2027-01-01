<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { usagePace } from '../../composables/docker/useContainerUsage'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { SharedResources } from '../../types/docker/docker'

/** What the numbers of the containers mean, or why there are none. */
const props = defineProps<{ usage: SharedResources | null; failure: CallFailure | null }>()

const { t } = useI18n()
const textOf = useFailureText()
const text = computed(() => {
  if (props.failure) return `${t('docker.usage.failed')} ${textOf(props.failure)}`
  if (!props.usage) return t('docker.usage.reading')
  const count = props.usage.cores
  return t('docker.usage.about', { count, seconds: usagePace / 1000 }, count)
})
</script>

<template>
  <p class="usage-line" role="status">{{ text }}</p>
</template>

<style scoped>
.usage-line {
  font-size: 12px;
  overflow-wrap: anywhere;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CpuReading, UsagePoint } from '../../types/monitoring/monitoring'
import type { AlertLimit } from '../../types/serveralert/serverAlert'
import UsagePanel from './UsagePanel.vue'

const props = defineProps<{ cpu: CpuReading; points: readonly UsagePoint[]; limit?: AlertLimit }>()

const { t } = useI18n()
const facts = computed(() =>
  [
    { name: t('monitoring.cpu.model'), value: props.cpu.model },
    { name: t('monitoring.cpu.load'), value: props.cpu.load.join(', ') },
  ].filter(({ value }) => value),
)
</script>

<template>
  <UsagePanel
    :title="t('monitoring.cpu.title')"
    :detail="t('monitoring.cpu.ofCores', cpu.cores)"
    :points="points"
    :facts="facts"
    :limit="limit"
  />
</template>

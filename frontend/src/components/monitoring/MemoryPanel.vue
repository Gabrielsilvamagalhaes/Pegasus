<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import type { MemoryReading, UsagePoint } from '../../types/monitoring/monitoring'
import type { AlertLimit } from '../../types/serveralert/serverAlert'
import UsagePanel from './UsagePanel.vue'

const props = defineProps<{ memory: MemoryReading; points: readonly UsagePoint[]; limit?: AlertLimit }>()

const { t } = useI18n()
const partOf = (used: number, total: number) =>
  t('monitoring.partOf', { used: longSize(used), total: longSize(total) })
const facts = computed(() => {
  const { total, available, swapTotal, swapFree } = props.memory
  return [
    { name: t('monitoring.memory.total'), value: longSize(total) },
    { name: t('monitoring.memory.available'), value: longSize(available) },
    {
      name: t('monitoring.memory.swap'),
      value: swapTotal ? partOf(swapTotal - swapFree, swapTotal) : t('monitoring.memory.noSwap'),
    },
  ]
})
</script>

<template>
  <UsagePanel
    :title="t('monitoring.memory.title')"
    :detail="partOf(memory.total - memory.available, memory.total)"
    :points="points"
    :facts="facts"
    :limit="limit"
  />
</template>

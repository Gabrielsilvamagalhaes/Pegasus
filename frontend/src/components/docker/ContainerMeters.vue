<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  containerMemoryShare,
  isMemoryAlmostFull,
  type MeasuredContainer,
} from '../../composables/docker/measuredContainers'
import { useUsageText } from '../../composables/docker/useUsageText'
import UsageMeter from './UsageMeter.vue'

/** The CPU and the memory of a container. Without `usage` they are still to come. */
const props = defineProps<{ usage?: MeasuredContainer }>()

const { t } = useI18n()
const text = useUsageText()
const cpu = computed(() => {
  const { usage } = props
  if (!usage) return { text: t('docker.reading'), share: 0 }
  return { text: text.cpu(usage), share: Math.min(1, usage.cpu), detail: text.cpuDetail(usage) }
})
const memory = computed(() => {
  const { usage } = props
  if (!usage) return { text: t('docker.reading'), share: 0 }
  return {
    text: text.memory(usage),
    share: containerMemoryShare(usage),
    detail: text.memoryDetail(usage),
    alarming: isMemoryAlmostFull(usage),
  }
})
</script>

<template>
  <div class="meters">
    <UsageMeter :label="t('docker.usage.cpu')" v-bind="cpu" />
    <UsageMeter :label="t('docker.usage.memory')" v-bind="memory" />
  </div>
</template>

<style scoped>
.meters {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  padding: 0 12px 11px 29px;
}
</style>

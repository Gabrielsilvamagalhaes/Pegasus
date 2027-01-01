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
/* One under the other in a narrow panel, where "1.5 GB of 2.0 GB" would be cut off. */
.meters {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(154px, 100%), 1fr));
  gap: 6px 16px;
  padding: 0 12px 11px 29px;
}
</style>

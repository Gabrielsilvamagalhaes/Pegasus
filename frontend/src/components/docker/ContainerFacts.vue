<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MeasuredContainer } from '../../composables/docker/measuredContainers'
import { useUsageText } from '../../composables/docker/useUsageText'
import type { Container } from '../../types/docker/docker'

/** The details of a container. `state` is in the words of its row, `usage` what it uses now. */
const props = defineProps<{ container: Container; state: string; usage?: MeasuredContainer }>()

const { t } = useI18n()
const { cpuDetail, memoryDetail } = useUsageText()
const facts = computed(() => {
  const { image, ports, networks, volumes } = props.container
  const none = t('docker.facts.none')
  return {
    state: props.state,
    ...(props.usage && { cpu: cpuDetail(props.usage), memory: memoryDetail(props.usage) }),
    image,
    ports: ports.join('\n') || t('docker.containers.noPorts'),
    networks: networks.join('\n') || none,
    volumes: volumes.join('\n') || none,
  }
})
</script>

<template>
  <dl>
    <template v-for="(value, key) in facts" :key="key">
      <dt>{{ t(`docker.facts.${key}`) }}</dt>
      <dd>{{ value }}</dd>
    </template>
  </dl>
</template>

<style scoped>
dl {
  display: grid;
  grid-template-columns: 74px minmax(0, 1fr);
  gap: 5px 10px;
  padding: 2px 12px 12px 29px;
  font-size: 12px;
}

dt {
  color: var(--text-muted);
}

dd {
  font-family: var(--font-terminal);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
</style>

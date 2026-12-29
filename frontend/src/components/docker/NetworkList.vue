<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import type { DockerService } from '../../services/docker/dockerService'
import type { DockerNetwork } from '../../types/docker/docker'
import DockerList from './DockerList.vue'
import DockerRow from './DockerRow.vue'

const props = defineProps<{ service: DockerService; sessionId: string; refreshes: number }>()

const { t } = useI18n()
const { value: networks, failure } = useDockerRead(
  () => props.service.networks(props.sessionId),
  [() => props.refreshes],
)
const summary = computed(() => {
  if (!networks.value) return ''
  const count = networks.value.length
  const builtIn = networks.value.filter(({ isBuiltIn }) => isBuiltIn).length
  return t('docker.networks.count', { count, builtIn }, count)
})
function lineOf({ driver, subnets }: DockerNetwork): string {
  if (driver === 'host') return t('docker.networks.host')
  if (driver === 'null') return t('docker.networks.none')
  return subnets.join(', ') || t('docker.networks.noRange')
}
</script>

<template>
  <DockerList :summary="summary" :failure="failure">
    <div v-if="networks?.length" class="box">
      <DockerRow
        v-for="network in networks"
        :key="network.name"
        :name="network.name"
        :line="lineOf(network)"
        :fact="network.driver"
        :detail="t('docker.usedBy', { count: network.usedBy }, network.usedBy)"
      />
    </div>
  </DockerList>
</template>

<style scoped src="./dockerList.css"></style>

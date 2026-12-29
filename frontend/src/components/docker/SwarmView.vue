<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import type { DockerService } from '../../services/docker/dockerService'
import type { SwarmNode, SwarmService } from '../../types/docker/docker'
import DockerList from './DockerList.vue'
import DockerNote from './DockerNote.vue'
import DockerRow from './DockerRow.vue'

/** The nodes and the services of the swarm, or why this server cannot list them. */
const props = defineProps<{ service: DockerService; sessionId: string; refreshes: number }>()

const { t, te } = useI18n()
const { value: swarm, failure } = useDockerRead(
  () => props.service.swarm(props.sessionId),
  [() => props.refreshes],
)
const outside = computed(() => (swarm.value?.role === 'manager' ? null : swarm.value))
const summary = computed(() => {
  if (!swarm.value) return ''
  const { nodes, services } = swarm.value
  const counts = {
    nodes: t('docker.swarm.nodeCount', { count: nodes.length }, nodes.length),
    services: t('docker.swarm.serviceCount', { count: services.length }, services.length),
  }
  return t('docker.swarm.summary', counts)
})
function roleOf({ managerStatus }: SwarmNode): string {
  if (managerStatus === 'Leader') return t('docker.swarm.leader')
  return t(managerStatus ? 'docker.swarm.manager' : 'docker.swarm.worker')
}
function availabilityOf({ availability }: SwarmNode): string {
  const key = `docker.swarm.availability.${availability.toLowerCase()}`
  return te(key) ? t(key) : availability
}
function placeOf({ ports, isGlobal }: SwarmService): string {
  if (ports.length) return ports.join(', ')
  return t(isGlobal ? 'docker.swarm.everyNode' : 'docker.swarm.noPorts')
}
</script>

<template>
  <DockerNote v-if="outside && !failure" :title="t(`docker.swarm.${outside.role}Title`)">
    {{ t(`docker.swarm.${outside.role}Text`, { managers: outside.managers.join(', ') }) }}
  </DockerNote>
  <DockerList v-else :summary="summary" :failure="failure">
    <h3>{{ t('docker.swarm.nodes') }}</h3>
    <div class="box">
      <DockerRow
        v-for="node in swarm?.nodes"
        :key="`${node.name} ${node.address}`"
        :name="node.name"
        :line="node.address"
        :fact="node.state"
        :bad="node.state !== 'Ready'"
        :detail="availabilityOf(node)"
        :tag="roleOf(node)"
      />
    </div>
    <h3>{{ t('docker.swarm.services') }}</h3>
    <div v-if="swarm?.services.length" class="box">
      <DockerRow
        v-for="item in swarm.services"
        :key="item.name"
        :name="item.name"
        :line="item.image"
        :fact="`${item.running}/${item.wanted}`"
        :bad="item.running !== item.wanted"
        :detail="placeOf(item)"
      />
    </div>
    <p v-else class="none">{{ t('docker.swarm.noServices') }}</p>
  </DockerList>
</template>

<style scoped src="./dockerList.css"></style>
<style scoped>
.none {
  padding: 0 2px;
  color: var(--text-muted);
}
</style>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import { useDockerUser } from '../../composables/docker/useDockerUser'
import { useFailureText } from '../../composables/useFailureText'
import type { DockerService } from '../../services/docker/dockerService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { TerminalService } from '../../services/terminal/terminalService'
import type { DockerView } from '../../types/docker/docker'
import type { SessionTab } from '../../types/tabs/tab'
import ContainerList from './ContainerList.vue'
import DockerHeading from './DockerHeading.vue'
import DockerTrouble from './DockerTrouble.vue'
import DockerUserLine from './DockerUserLine.vue'
import DockerViews from './DockerViews.vue'
import ImageList from './ImageList.vue'
import NetworkList from './NetworkList.vue'
import SwarmView from './SwarmView.vue'
import VolumeList from './VolumeList.vue'

/** Docker on one server. `tab` is any live session there. */
const props = defineProps<{
  tab: SessionTab
  service: DockerService
  terminal: TerminalService
  clipboard: TerminalClipboard
}>()
const emit = defineEmits<{ close: [] }>()

const lists = { images: ImageList, volumes: VolumeList, networks: NetworkList, swarm: SwarmView }
const { t } = useI18n()
const textOf = useFailureText()
const view = ref<DockerView>('containers')
const refreshes = ref(0)
const overview = useDockerRead(() => props.service.overview(props.tab.sessionId), [refreshes])
const { value: found, failure, isReading } = overview
const { offered, refusal, use } = useDockerUser(props.service, {
  sessionId: () => props.tab.sessionId,
  failure,
  refresh: () => refreshes.value++,
})

// A new session may do what the last one could not: it is back, or in the docker group.
// It also takes over what the last one was asked when it ended.
watch(
  () => props.tab.sessionId,
  () => {
    if (failure.value || isReading.value) refreshes.value++
  },
)

const title = computed(() => t('docker.on', { host: props.tab.label || props.tab.address }))
const list = computed(() => (view.value === 'containers' ? null : lists[view.value]))
const detail = computed(() => {
  const states: Record<string, string> = {
    'docker.not_found': t('docker.trouble.not_found.state'),
    'docker.no_permission': t('docker.trouble.no_permission.state'),
    'docker.user_refused': t('docker.trouble.no_permission.state'),
    'docker.not_running': t('docker.trouble.not_running.state'),
  }
  if (failure.value) return states[failure.value.code] ?? ''
  if (!found.value) return t('docker.reading')
  const { engine, compose } = found.value
  return t(compose ? 'docker.versions' : 'docker.version', { engine, compose })
})
</script>

<template>
  <DockerHeading
    :title="title"
    :detail="detail"
    :reading="isReading"
    refreshable
    @refresh="refreshes++"
    @close="emit('close')"
  />
  <DockerTrouble
    v-if="failure"
    :failure="failure"
    :user="tab.user"
    :offered="offered"
    :refusal="refusal"
    :clipboard="clipboard"
    @retry="refreshes++"
    @use="use"
  />
  <!-- Hidden and not removed on a failure: what the user opened and typed there stays. -->
  <div v-if="found" v-show="!failure" class="views">
    <DockerUserLine v-if="found.user" :user="found.user" @stop="use('')" />
    <p v-if="refusal" class="refusal" role="alert">{{ textOf(refusal) }}</p>
    <DockerViews v-model="view" />
    <ContainerList
      v-show="view === 'containers'"
      :containers="found.containers"
      :watched="view === 'containers' && !failure"
      :tab="tab"
      :service="service"
      :terminal="terminal"
      :clipboard="clipboard"
      :refresh="overview.read"
    />
    <component
      :is="list"
      v-if="list"
      :service="service"
      :session-id="tab.sessionId"
      :refreshes="refreshes"
    />
  </div>
</template>

<style scoped>
.views {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.refusal {
  margin: 0 14px 10px;
  color: var(--danger);
}
</style>

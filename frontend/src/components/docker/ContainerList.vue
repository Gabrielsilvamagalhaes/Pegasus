<script setup lang="ts">
import { computed, inject, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupContainers } from '../../composables/docker/containerGroups'
import { useContainerActions } from '../../composables/docker/useContainerActions'
import { useContainerTab } from '../../composables/docker/useContainerTab'
import { useServerPorts } from '../../composables/serverports/useServerPorts'
import type { DockerService } from '../../services/docker/dockerService'
import { serverPortsServiceKey } from '../../services/serverports/serverPortsService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { TerminalService } from '../../services/terminal/terminalService'
import { linkOpenerKey } from '../../services/window/linkOpener'
import type { Container, ContainerSearch } from '../../types/docker/docker'
import type { SessionTab } from '../../types/tabs/tab'
import ContainerFilter from './ContainerFilter.vue'
import ContainerGroup from './ContainerGroup.vue'
import ContainerRow from './ContainerRow.vue'
import DockerFailure from './DockerFailure.vue'

/** The containers of a server by project, and what the user can do to them. */
const props = defineProps<{
  containers: readonly Container[]
  tab: SessionTab
  service: DockerService
  terminal: TerminalService
  clipboard: TerminalClipboard
  refresh: () => Promise<void>
}>()

const { t } = useI18n()
// Optional: without the service a port is text.
const portsService = inject(serverPortsServiceKey, null)
const ports =
  portsService &&
  useServerPorts(portsService, inject(linkOpenerKey, null), () => props.tab.sessionId)
const search = ref<ContainerSearch>({ text: '', condition: null })
const groups = computed(() => groupContainers(props.containers, search.value))
const shut = reactive(new Set<string>())
const { working, failed, change, open } = useContainerActions(props.service, {
  sessionId: () => props.tab.sessionId,
  refresh: () => props.refresh(),
  openTab: useContainerTab(props.service, props.terminal, () => props.tab),
})
const failedTitle = computed(() => {
  if (!failed.value) return ''
  const { asked, name } = failed.value
  return t(`docker.failed.${asked}`, { name: name || t('docker.containers.alone') })
})
const emptyText = computed(() => {
  if (groups.value.length) return ''
  return t(props.containers.length ? 'docker.containers.noMatch' : 'docker.containers.empty')
})

function onGroupToggle(project: string): void {
  if (!shut.delete(project)) shut.add(project)
}
</script>

<template>
  <div class="list">
    <ContainerFilter v-if="containers.length" v-model="search" :containers="containers" />
    <DockerFailure
      v-if="failed"
      :title="failedTitle"
      :failure="failed.failure"
      @dismiss="failed = null"
    />
    <p v-if="emptyText">{{ emptyText }}</p>
    <ContainerGroup
      v-for="group in groups"
      :key="group.project"
      :group="group"
      :open="!shut.has(group.project)"
      @toggle="onGroupToggle(group.project)"
      @change="(action, chosen) => change(action, chosen, group.project)"
    >
      <ContainerRow
        v-for="container in group.shown"
        :key="container.id"
        :container="container"
        :working="working.get(container.id)"
        :ports="ports"
        @change="(action) => change(action, [container], container.name)"
        @open="(program) => open(program, container)"
        @copy="(text) => clipboard.write(text)"
      />
    </ContainerGroup>
  </div>
</template>

<style scoped src="./dockerList.css"></style>

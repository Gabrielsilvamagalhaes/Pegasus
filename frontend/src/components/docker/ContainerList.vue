<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupContainers } from '../../composables/docker/containerGroups'
import { useContainerActions } from '../../composables/docker/useContainerActions'
import { useContainerTab } from '../../composables/docker/useContainerTab'
import type { DockerService } from '../../services/docker/dockerService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { TerminalService } from '../../services/terminal/terminalService'
import type { Container } from '../../types/docker/docker'
import type { SessionTab } from '../../types/tabs/tab'
import ContainerFailure from './ContainerFailure.vue'
import ContainerFilter from './ContainerFilter.vue'
import ContainerGroup from './ContainerGroup.vue'
import ContainerRow from './ContainerRow.vue'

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
const filter = ref('')
const groups = computed(() => groupContainers(props.containers, filter.value))
const shut = reactive(new Set<string>())
const { working, failed, change, open } = useContainerActions(props.service, {
  sessionId: () => props.tab.sessionId,
  refresh: () => props.refresh(),
  openTab: useContainerTab(props.service, props.terminal, () => props.tab),
})
const counts = computed(() => ({
  up: props.containers.filter(({ isUp }) => isUp).length,
  all: props.containers.length,
}))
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
    <ContainerFilter v-if="containers.length" v-model="filter" :counts="counts" />
    <ContainerFailure v-if="failed" :failed="failed" @dismiss="failed = null" />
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
        @change="(action) => change(action, [container], container.name)"
        @open="(program) => open(program, container)"
        @copy="(text) => clipboard.write(text)"
      />
    </ContainerGroup>
  </div>
</template>

<style scoped src="./dockerList.css"></style>

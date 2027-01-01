<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MeasuredContainer } from '../../composables/docker/measuredContainers'
import type { ServerPorts } from '../../composables/serverports/useServerPorts'
import type { Container, ContainerAction, ContainerProgram } from '../../types/docker/docker'
import ContainerPortNews from '../serverports/ContainerPortNews.vue'
import ContainerPorts from '../serverports/ContainerPorts.vue'
import ConfirmLine from './ConfirmLine.vue'
import ContainerDot from './ContainerDot.vue'
import ContainerFacts from './ContainerFacts.vue'
import ContainerMenu from './ContainerMenu.vue'
import ContainerMeters from './ContainerMeters.vue'
import DockerButton from './DockerButton.vue'

/**
 * One container. `working` is what it is doing because the user asked, `usage` what it uses now,
 * and `measuring` tells that this is still to come. `ports` opens its ports.
 */
const props = defineProps<{
  container: Container
  working?: ContainerAction
  usage?: MeasuredContainer
  measuring?: boolean
  ports?: ServerPorts | null
}>()
const emit = defineEmits<{
  change: [action: ContainerAction]
  open: [program: ContainerProgram]
  copy: [text: string]
}>()

const { t } = useI18n()
const isOpen = ref(false)
const asking = ref<'stop' | 'remove' | null>(null)
const name = computed(() => props.container.name)
const state = computed(() => {
  if (props.working) return t(`docker.working.${props.working}`)
  const { status } = props.container
  return status === 'Created' ? t('docker.containers.neverStarted') : status
})
const line = computed(() => {
  const { condition, status, ports } = props.container
  if (props.working || condition !== 'running' || status.endsWith('(Paused)')) return state.value
  return ports.join(', ') || t('docker.containers.noPorts')
})
/** The ones of a container that does something else lead nowhere. */
const linked = computed(() => {
  const { condition, status, published } = props.container
  const isReady = !props.working && condition === 'running' && !status.endsWith('(Paused)')
  return isReady && published.length ? props.ports : null
})
/** One that keeps restarting may never be measured, so it does not wait for it. */
const hasMeters = computed(() => {
  const { isUp, condition } = props.container
  if (props.working || !isUp) return false
  return !!props.usage || (!!props.measuring && condition === 'running')
})
/** Nobody changes a container that is changing already. */
const buttons = computed(() => {
  if (props.working) return 'none'
  if (!props.container.isUp) return 'down'
  return props.container.condition === 'failing' ? 'failing' : 'up'
})

function onConfirm(action: ContainerAction): void {
  asking.value = null
  emit('change', action)
}
</script>

<template>
  <div class="row" :data-container="name">
    <div class="head">
      <div class="identity" :class="{ linked }">
        <button
          type="button"
          class="quiet about"
          name="container-details"
          :aria-expanded="isOpen"
          @click="isOpen = !isOpen"
        >
          <ContainerDot :condition="container.condition" :working="!!working" />
          <span class="words">
            <strong>{{ name }}</strong>
            <span v-if="!linked" class="line">{{ line }}</span>
          </span>
        </button>
        <ContainerPorts v-if="linked" :container="container" :ports="linked" />
      </div>
      <DockerButton
        v-if="buttons === 'up'"
        name="open-shell"
        icon="promptLine"
        :label="t('docker.container.shell', { name })"
        @click="emit('open', 'shell')"
      />
      <DockerButton
        v-if="buttons === 'failing'"
        name="follow-logs"
        icon="log"
        :label="t('docker.container.logs', { name })"
        @click="emit('open', 'logs')"
      />
      <DockerButton
        v-if="buttons === 'up'"
        name="restart-container"
        icon="refresh"
        :label="t('docker.container.restart', { name })"
        @click="emit('change', 'restart')"
      />
      <DockerButton
        v-if="buttons === 'up' || buttons === 'failing'"
        name="stop-container"
        icon="stopBox"
        :label="t('docker.container.stop', { name })"
        @click="asking = asking === 'stop' ? null : 'stop'"
      />
      <DockerButton
        v-if="buttons === 'down'"
        name="start-container"
        icon="play"
        :label="t('docker.container.start', { name })"
        @click="emit('change', 'start')"
      />
      <ContainerMenu
        :container="container"
        :working="!!working"
        @open="(program) => emit('open', program)"
        @copy="(text) => emit('copy', text)"
        @remove="asking = 'remove'"
      />
    </div>
    <ContainerMeters v-if="hasMeters" :usage="usage" />
    <ContainerPortNews v-if="linked" :container="container" :ports="linked" />
    <ConfirmLine
      v-if="asking && !working"
      :question="t(`docker.container.ask.${asking}`, { name })"
      :yes="t(`docker.container.confirm.${asking}`)"
      :no="t(asking === 'stop' ? 'docker.keepRunning' : 'docker.keepContainer')"
      @confirm="onConfirm(asking)"
      @cancel="asking = null"
    />
    <ContainerFacts
      v-if="isOpen"
      :container="container"
      :state="state"
      :usage="hasMeters ? usage : undefined"
    />
  </div>
</template>

<style scoped src="./containerRow.css"></style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ServiceAction, SystemdUnit } from '../../types/systemd/systemd'
import DockerButton from '../docker/DockerButton.vue'
import type { IconName } from '../icons/iconShapes'
import ServiceMenu from './ServiceMenu.vue'

/** What the user can do to one service, off for a user that cannot become root. */
const props = defineProps<{
  service: SystemdUnit
  name: string
  user: string
  mayAct: boolean
  working: boolean
}>()
const emit = defineEmits<{ ask: [action: ServiceAction]; logs: []; copy: [text: string] }>()

const { t } = useI18n()
const isDown = computed(() => ['stopped', 'failed'].includes(props.service.state))
const startLabel = computed(() =>
  props.service.state === 'failed' ? 'systemd.actions.startAgain' : 'systemd.actions.start',
)
/** Nobody changes a service that is changing already. */
const buttons = computed((): { action: ServiceAction; icon: IconName; label: string }[] => {
  if (props.working) return []
  if (isDown.value) return [{ action: 'start', icon: 'play', label: startLabel.value }]
  return [
    { action: 'restart', icon: 'refresh', label: 'systemd.actions.restart' },
    { action: 'stop', icon: 'stopBox', label: 'systemd.actions.stop' },
  ]
})

function labelOf(key: string): string {
  return props.mayAct ? t(key, { name: props.name }) : t('systemd.denied', { user: props.user })
}
</script>

<template>
  <DockerButton
    name="follow-service-logs"
    icon="log"
    :label="t('systemd.actions.logs', { name })"
    @click="emit('logs')"
  />
  <DockerButton
    v-for="{ action, icon, label } in buttons"
    :key="action"
    :name="`${action}-service`"
    :icon="icon"
    :label="labelOf(label)"
    :disabled="!mayAct"
    @click="emit('ask', action)"
  />
  <ServiceMenu
    :service="service"
    :name="name"
    :can-reload="service.canReload && !isDown && mayAct && !working"
    @reload="emit('ask', 'reload')"
    @copy="(text) => emit('copy', text)"
  />
</template>

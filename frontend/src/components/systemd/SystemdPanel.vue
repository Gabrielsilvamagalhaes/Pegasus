<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import { useFailureText } from '../../composables/useFailureText'
import type { SystemdService } from '../../services/systemd/systemdService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { TerminalService } from '../../services/terminal/terminalService'
import type { SessionTab } from '../../types/tabs/tab'
import DockerNote from '../docker/DockerNote.vue'
import ServiceList from './ServiceList.vue'
import SystemdHeading from './SystemdHeading.vue'

/** The services of one server. `tab` is any live session there. */
const props = defineProps<{
  tab: SessionTab
  service: SystemdService
  terminal: TerminalService
  clipboard: TerminalClipboard
}>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const overview = useDockerRead(() => props.service.overview(props.tab.sessionId), [])
const { value: found, failure, isReading, read } = overview

// A new session may do what the last one could not. It also takes over what the last one
// was asked when it ended.
watch(
  () => props.tab.sessionId,
  () => {
    if (failure.value || isReading.value) void read()
  },
)

const looks = ref(0)

function onRefresh(): void {
  looks.value++
  void read()
}

const title = computed(() => t('systemd.on', { host: props.tab.label || props.tab.address }))
const detail = computed(() => {
  if (failure.value) return ''
  return found.value
    ? t('systemd.version', { version: found.value.version })
    : t('systemd.reading')
})
const isOtherInit = computed(() => failure.value?.code === 'systemd.not_systemd')
const trouble = computed(() => {
  if (!failure.value) return null
  if (!isOtherInit.value) {
    return { title: t('systemd.trouble.other.title'), text: textOf(failure.value) }
  }
  const key = 'systemd.trouble.not_systemd'
  return { title: t(`${key}.title`), text: t(`${key}.text`) }
})
</script>

<template>
  <SystemdHeading
    :title="title"
    :detail="detail"
    :reading="isReading"
    refreshable
    @refresh="onRefresh"
    @close="emit('close')"
  />
  <DockerNote v-if="trouble" :title="trouble.title">
    {{ trouble.text }}
    <template v-if="!isOtherInit" #way>
      <button type="button" name="retry-services" @click="read">
        {{ t('systemd.trouble.retry') }}
      </button>
    </template>
  </DockerNote>
  <!-- Hidden and not removed on a failure: what the user opened and typed there stays. -->
  <ServiceList
    v-if="found"
    v-show="!failure"
    :overview="found"
    :tab="tab"
    :service="service"
    :terminal="terminal"
    :clipboard="clipboard"
    :refresh="read"
    :looks="looks"
  />
</template>

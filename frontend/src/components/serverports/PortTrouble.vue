<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CallFailure } from '../../services/callFailure'
import type { ServerPort } from '../../types/serverports/serverPort'
import DockerFailure from '../docker/DockerFailure.vue'

/** Why a port did not open. `container` says that it is one of a container. */
const props = defineProps<{ port: ServerPort; failure: CallFailure; container?: boolean }>()
const emit = defineEmits<{ dismiss: [] }>()

const { t, te } = useI18n()
const title = computed(() => {
  const key = `serverports.failed.${props.failure.code.split('.')[1]}`
  return t(te(key) ? key : 'serverports.failed.other', { port: props.port.port })
})
const reason = computed(() => {
  const isStarting = props.container && props.failure.code === 'serverports.no_answer'
  return isStarting ? { ...props.failure, code: 'serverports.container_starting' } : props.failure
})
</script>

<template>
  <DockerFailure :title="title" :failure="reason" @dismiss="emit('dismiss')" />
</template>

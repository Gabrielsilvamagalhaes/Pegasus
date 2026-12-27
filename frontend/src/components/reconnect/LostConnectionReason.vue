<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { reconnectServiceKey } from '../../services/reconnect/reconnectService'
import type { TerminalSessionId } from '../../types/terminal/terminal'

const props = defineProps<{ sessionId: TerminalSessionId }>()

const { t } = useI18n()
const service = injectRequired(reconnectServiceKey)
const key = computed(() =>
  service.wasUnanswered(props.sessionId)
    ? 'reconnect.reason.noReply'
    : 'reconnect.reason.connection_lost',
)
</script>

<template>
  <p>{{ t(key) }}</p>
</template>

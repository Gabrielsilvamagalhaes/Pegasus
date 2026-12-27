<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { reconnectServiceKey } from '../../services/reconnect/reconnectService'
import type { TerminalSessionId } from '../../types/terminal/terminal'

const props = defineProps<{ sessionId: TerminalSessionId }>()

const { t } = useI18n()
const service = injectRequired(reconnectServiceKey)
const reason = computed(() =>
  t(service.wasUnanswered(props.sessionId) ? 'reconnect.mark.noReply' : 'reconnect.mark.lost'),
)
</script>

<template>
  <span class="mark" role="img" :aria-label="reason" :title="reason">
    {{ t('reconnect.mark.symbol') }}
  </span>
</template>

<style scoped>
.mark {
  color: var(--danger);
}
</style>

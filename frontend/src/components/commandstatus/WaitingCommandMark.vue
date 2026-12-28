<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useWaitingCommand } from '../../composables/commandstatus/useWaitingCommand'
import { commandStatusServiceKey } from '../../services/commandstatus/commandStatusService'
import { injectRequired } from '../../services/injectRequired'
import type { TerminalSessionId } from '../../types/terminal/terminal'

const props = defineProps<{ sessionId: TerminalSessionId }>()

const { t } = useI18n()
const isWaiting = useWaitingCommand(injectRequired(commandStatusServiceKey), props.sessionId)
</script>

<template>
  <span v-if="isWaiting" class="badge waiting-mark" role="status" :title="t('commandstatus.explanation')">
    {{ t('commandstatus.mark') }}
  </span>
</template>

<style scoped>
.waiting-mark {
  color: var(--agent);
}
</style>

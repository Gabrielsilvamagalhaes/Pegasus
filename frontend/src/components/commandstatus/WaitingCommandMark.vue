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
  <span v-if="isWaiting" class="waiting-mark" role="status" :title="t('commandstatus.explanation')">
    {{ t('commandstatus.mark') }}
  </span>
</template>

<style scoped>
.waiting-mark {
  padding: 0 6px;
  border: 1px solid var(--accent);
  border-radius: 4px;
  color: var(--text);
  font-size: 12px;
  font-weight: 600;
}
</style>

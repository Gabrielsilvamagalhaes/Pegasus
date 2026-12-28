<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { reconnectServiceKey } from '../../services/reconnect/reconnectService'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import WindowIcon from '../icons/WindowIcon.vue'

const props = defineProps<{ sessionId: TerminalSessionId }>()

const { t } = useI18n()
const service = injectRequired(reconnectServiceKey)
const reason = computed(() =>
  t(service.wasUnanswered(props.sessionId) ? 'reconnect.mark.noReply' : 'reconnect.mark.lost'),
)
</script>

<template>
  <span class="mark" :title="reason">
    <WindowIcon name="disconnected" :size="18" :label="reason" />
  </span>
</template>

<style scoped>
/* First in the row of its tab, in place of who controls it. */
.mark {
  display: flex;
  flex: none;
  order: -1;
  color: var(--danger);
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTerminalControl } from '../../composables/takeover/useTerminalControl'
import { injectRequired } from '../../services/injectRequired'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import type { TerminalController } from '../../types/takeover/terminalControl'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import PegasusMark from '../icons/PegasusMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'

const props = defineProps<{ sessionId: TerminalSessionId; opener: TerminalController }>()

const { t } = useI18n()
const control = useTerminalControl(
  injectRequired(takeoverServiceKey),
  props.sessionId,
  props.opener,
)
const meaning = computed(() => {
  if (props.opener === 'user' && control.value.controller === 'user') return t('agenttab.yours')
  return t(`agenttab.${props.opener}.${control.value.controller}`)
})
</script>

<template>
  <span class="symbol" :class="[control.controller, `opened-by-${opener}`]" :title="meaning">
    <PegasusMark v-if="control.controller === 'agent'" simple :size="18" :label="meaning" />
    <WindowIcon v-else name="user" :size="18" :label="meaning" />
  </span>
</template>

<style scoped>
/* First in the row, before the name. */
.symbol {
  display: flex;
  flex: none;
  order: -1;
}

.agent {
  color: var(--agent);
}

.user {
  color: var(--you);
}
</style>

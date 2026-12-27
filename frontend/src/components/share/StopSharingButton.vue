<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useStopSharing } from '../../composables/share/useStopSharing'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { shareServiceKey } from '../../services/share/shareService'
import type { TerminalSessionId } from '../../types/terminal/terminal'

const props = defineProps<{ sessionId: TerminalSessionId }>()

const { t } = useI18n()
const textOf = useFailureText()
const { stopping, failure, stop } = useStopSharing(injectRequired(shareServiceKey), props.sessionId)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <span v-if="failureText" class="failure" role="alert">{{ failureText }}</span>
  <!-- A click leaves the focus in the terminal: the user goes on typing there. -->
  <button
    type="button"
    name="stop-sharing"
    :disabled="stopping"
    @mousedown.prevent
    @click="stop"
  >
    {{ t('share.stop') }}
  </button>
</template>

<style scoped>
.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
}

button {
  flex: none;
  padding: 7px 14px;
  border: 1px solid var(--danger);
  border-radius: 6px;
  background: transparent;
}

button:disabled {
  opacity: 0.6;
}
</style>

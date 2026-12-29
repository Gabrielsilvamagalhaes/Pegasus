<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatStage } from '../../composables/chat/useChatReadiness'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'
import CommandToCopy from '../claudecode/CommandToCopy.vue'
import PegasusMark from '../icons/PegasusMark.vue'

/** What is left to do before the first message, one step at a time. */
const props = defineProps<{
  stage: Exclude<ChatStage, 'ready'>
  registration: ClaudeCodeRegistration | null
  /** Why connecting failed, or empty. */
  failureText: string
  isChecking: boolean
  clipboard: TerminalClipboard
}>()
const emit = defineEmits<{ connect: []; check: [] }>()

const { t } = useI18n()
/** The steps the user takes in a terminal of their own. */
const isElsewhere = computed(() =>
  ['cli_missing', 'relay_missing', 'signed_out'].includes(props.stage),
)
const command = computed(() => {
  if (props.stage === 'signed_out') return 'claude'
  return props.stage === 'cli_missing' ? (props.registration?.manualCommand ?? '') : ''
})
const searched = computed(() => props.registration?.relaySearched ?? '')
</script>

<template>
  <section aria-live="polite">
    <PegasusMark v-if="!isElsewhere" class="mark" :size="30" simple />
    <h3>{{ t(`chat.setup.${stage}.title`) }}</h3>
    <p>{{ t(`chat.setup.${stage}.text`, { searched }) }}</p>
    <CommandToCopy v-if="command" :command="command" :clipboard="clipboard" />
    <p v-if="failureText && stage === 'not_connected'" class="failure">{{ failureText }}</p>
    <button
      v-if="stage === 'not_connected'"
      type="button"
      class="primary"
      name="connect-chat"
      @click="emit('connect')"
    >
      {{ t('chat.setup.not_connected.title') }}
    </button>
    <button
      v-else-if="isElsewhere"
      type="button"
      name="check-chat"
      :disabled="isChecking"
      @click="emit('check')"
    >
      {{ t('chat.setup.check') }}
    </button>
  </section>
</template>

<style scoped>
section {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 14px;
  align-items: flex-start;
  min-height: 0;
  padding: 20px;
  overflow-y: auto;
}

/* In the middle, but never cut off at the top as justify-content would. */
section::before,
section::after {
  flex: 1;
  content: "";
}

h3 {
  margin: 0;
  font: 600 18px / 1.3 var(--font-ui);
}

p {
  line-height: 1.5;
}

p:not(.failure) {
  color: var(--text-muted);
}

.mark {
  color: var(--agent);
}

button {
  min-height: 40px;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClaudeCodeRegistration } from '../../composables/claudecode/useClaudeCodeRegistration'
import { useFailureText } from '../../composables/useFailureText'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import ClaudeCodeNotice from './ClaudeCodeNotice.vue'

const props = defineProps<{ service: ClaudeCodeService; clipboard: TerminalClipboard }>()

const { t } = useI18n()
const textOf = useFailureText()
const { registration, agentConnected, busy, failure, toggle, refresh } = useClaudeCodeRegistration(
  props.service,
)

const buttonText = computed(() => {
  if (busy.value) return t('claudecode.working')
  return t(registration.value?.registered ? 'claudecode.disconnect' : 'claudecode.connect')
})
const canToggle = computed(() => {
  const known = registration.value
  return !!known?.cliFound && (known.registered || known.relayPath !== '')
})
const registrationText = computed(() => {
  if (!registration.value?.cliFound) return ''
  return t(registration.value.registered ? 'claudecode.registered' : 'claudecode.notRegistered')
})
const agentText = computed(() =>
  t(agentConnected.value ? 'claudecode.agentConnected' : 'claudecode.noAgent'),
)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const output = computed(() => failure.value?.params.output ?? '')
</script>

<template>
  <section class="claude-code">
    <span data-status="registration">{{ registrationText }}</span>
    <span data-status="agent" :class="{ connected: agentConnected }">{{ agentText }}</span>
    <button type="button" name="claude-code-toggle" :disabled="busy || !canToggle" @click="toggle">
      {{ buttonText }}
    </button>
    <ClaudeCodeNotice
      :registration="registration"
      :failure-text="failureText"
      :output="output"
      :busy="busy"
      :clipboard="clipboard"
      @check-again="refresh"
    />
  </section>
</template>

<style scoped>
.claude-code {
  position: relative;
  display: flex;
  gap: 12px;
  justify-content: flex-end;
  align-items: center;
  padding: 4px 8px;
  border-bottom: 1px solid var(--border);
  color: var(--text-muted);
}

.connected {
  color: var(--accent);
}

button {
  background: var(--surface-raised);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 2px 10px;
  cursor: pointer;
}

button:disabled {
  cursor: default;
  opacity: 0.6;
}
</style>

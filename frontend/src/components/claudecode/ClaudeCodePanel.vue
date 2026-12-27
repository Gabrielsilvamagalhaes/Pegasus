<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClaudeCodeRegistration } from '../../composables/claudecode/useClaudeCodeRegistration'
import { useFailureText } from '../../composables/useFailureText'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import ClaudeCodeNotice from './ClaudeCodeNotice.vue'
import ClaudeCodeReplace from './ClaudeCodeReplace.vue'

const props = defineProps<{ service: ClaudeCodeService; clipboard: TerminalClipboard }>()

const { t } = useI18n()
const textOf = useFailureText()
const claudeCode = useClaudeCodeRegistration(props.service)
const { registration, agentConnected, busy, failure, restoreCommand } = claudeCode
const { toggle, replace, refresh } = claudeCode
const confirming = ref(false)

const state = computed(() => (registration.value?.cliFound ? registration.value.state : null))
const buttonText = computed(() => {
  if (busy.value) return t('claudecode.working')
  if (state.value === 'registered') return t('claudecode.disconnect')
  return t(state.value === 'other_command' ? 'claudecode.replace' : 'claudecode.connect')
})
const canToggle = computed(() => {
  if (state.value === 'registered') return true
  const replaceable = state.value === 'not_registered' || state.value === 'other_command'
  return replaceable && registration.value?.relayPath !== ''
})
const statusKeys = {
  registered: 'claudecode.registered',
  not_registered: 'claudecode.notRegistered',
  other_command: 'claudecode.otherCommandStatus',
  other_scope: 'claudecode.otherScopeStatus',
  unknown: 'claudecode.unknownStatus',
} as const
const registrationText = computed(() => (state.value ? t(statusKeys[state.value]) : ''))

// Replacing removes an entry, so the button only asks: the notice confirms.
function onToggleClick(): void {
  if (state.value === 'other_command') confirming.value = true
  else void toggle()
}

function onReplaceConfirm(seen: string): void {
  confirming.value = false
  void replace(seen)
}
const agentText = computed(() =>
  t(agentConnected.value ? 'claudecode.agentConnected' : 'claudecode.noAgent'),
)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const output = computed(() => failure.value?.params.output ?? '')
const recovery = computed(() => {
  if (restoreCommand.value) {
    return { intro: t('claudecode.restoreBy'), command: restoreCommand.value }
  }
  const command = failure.value?.params.replaceBy
  return command ? { intro: t('claudecode.replaceBy'), command } : null
})
</script>

<template>
  <section class="claude-code">
    <span data-status="registration">{{ registrationText }}</span>
    <span data-status="agent" :class="{ connected: agentConnected }">{{ agentText }}</span>
    <button type="button" name="claude-code-toggle" :disabled="busy || !canToggle" @click="onToggleClick">
      {{ buttonText }}
    </button>
    <ClaudeCodeNotice
      :registration="registration"
      :failure-text="failureText"
      :output="output"
      :recovery="recovery"
      :busy="busy"
      :clipboard="clipboard"
      @check-again="refresh"
    >
      <ClaudeCodeReplace
        v-if="confirming && registration && state === 'other_command'"
        :found="registration.foundCommand"
        :relay="registration.relayPath"
        @confirm="onReplaceConfirm"
        @cancel="confirming = false"
      />
    </ClaudeCodeNotice>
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

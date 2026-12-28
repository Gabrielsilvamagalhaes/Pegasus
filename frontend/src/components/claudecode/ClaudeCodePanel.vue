<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClaudeCodeRecoveries } from '../../composables/claudecode/useClaudeCodeRecoveries'
import { useClaudeCodeRegistration } from '../../composables/claudecode/useClaudeCodeRegistration'
import { useFailureText } from '../../composables/useFailureText'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import { usePanelStore } from '../../stores/window/usePanelStore'
import AgentClientsSection from '../agentclients/AgentClientsSection.vue'
import WindowDialog from '../window/WindowDialog.vue'
import ClaudeCodeNotice from './ClaudeCodeNotice.vue'
import ClaudeCodeReplace from './ClaudeCodeReplace.vue'
import ClaudeCodeRow from './ClaudeCodeRow.vue'

const props = defineProps<{ service: ClaudeCodeService; clipboard: TerminalClipboard }>()

const { t } = useI18n()
const textOf = useFailureText()
const panels = usePanelStore()
const claudeCode = useClaudeCodeRegistration(props.service)
const { registration, agentConnected, busy, failure, lostEntries } = claudeCode
const { toggle, replace, refresh, dismiss } = claudeCode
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

/** Connects right away where nothing stands in the way. Everything else is explained. */
function onRowClick(): void {
  if (busy.value) return
  if (state.value === 'not_registered' && canToggle.value) void toggle()
  else panels.isClaudeCodeOpen = true
}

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
const recoveries = useClaudeCodeRecoveries(failure, lostEntries)
const needsAttention = computed(
  () =>
    failure.value !== null ||
    recoveries.value.length > 0 ||
    registration.value?.relayPath === '' ||
    state.value === 'other_command' ||
    state.value === 'other_scope',
)
</script>

<template>
  <ClaudeCodeRow
    :attention="needsAttention"
    :connected="agentConnected"
    :registered="state === 'registered'"
    :connecting="busy && state === 'not_registered'"
    @press="onRowClick"
  />
  <!-- What it finds out by itself shows in the row. Only the user opens the dialog. -->
  <WindowDialog v-model:open="panels.isClaudeCodeOpen" :title="t('claudecode.title')">
    <div class="status">
      <span data-status="registration">{{ registrationText }}</span>
      <span data-status="agent" :class="{ connected: agentConnected }">{{ agentText }}</span>
    </div>
    <ClaudeCodeNotice
      :registration="registration"
      :failure-text="failureText"
      :output="output"
      :recoveries="recoveries"
      :busy="busy"
      :clipboard="clipboard"
      @check-again="refresh"
      @dismiss="dismiss"
    >
      <ClaudeCodeReplace
        v-if="confirming && registration && state === 'other_command'"
        :found="registration.foundCommand"
        :relay="registration.relayPath"
        @confirm="onReplaceConfirm"
        @cancel="confirming = false"
      />
    </ClaudeCodeNotice>
    <button
      type="button"
      class="toggle"
      name="claude-code-toggle"
      :disabled="busy || !canToggle"
      @click="onToggleClick"
    >
      {{ buttonText }}
    </button>
    <AgentClientsSection />
  </WindowDialog>
</template>

<style scoped>
.status {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 16px;
  color: var(--text-muted);
}

.connected {
  color: var(--agent);
}

.toggle {
  align-self: flex-start;
}
</style>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClaudeCodeRecoveries } from '../../composables/claudecode/useClaudeCodeRecoveries'
import { useClaudeCodeStatus } from '../../composables/claudecode/useClaudeCodeStatus'
import { useFailureText } from '../../composables/useFailureText'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import { useClaudeCodeStore } from '../../stores/claudecode/useClaudeCodeStore'
import AgentClientsSection from '../agentclients/AgentClientsSection.vue'
import SeveralAgentsSection from '../chatagents/SeveralAgentsSection.vue'
import ClaudeMark from '../icons/ClaudeMark.vue'
import ClaudeCodeNotice from './ClaudeCodeNotice.vue'
import ClaudeCodeReplace from './ClaudeCodeReplace.vue'

const props = defineProps<{ service: ClaudeCodeService; clipboard: TerminalClipboard }>()

const { t } = useI18n()
const textOf = useFailureText()
const claudeCode = useClaudeCodeStore().registrationOf(props.service)
const { registration, agentConnected, busy, failure, lostEntries } = claudeCode
const { toggle, replace, refresh, dismiss } = claudeCode
const confirming = ref(false)

const { state, needsAttention } = useClaudeCodeStatus(claudeCode)
const isCliMissing = computed(() => registration.value?.cliFound === false)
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
const statusText = computed(() => {
  if (isCliMissing.value) return t('claudecode.cliMissingStatus')
  if (agentConnected.value) return t('claudecode.agentConnected')
  return state.value ? t(statusKeys[state.value]) : ''
})

// Replacing removes an entry, so the button only asks: the notice confirms.
function onToggleClick(): void {
  if (state.value === 'other_command') confirming.value = true
  else void toggle()
}

function onReplaceConfirm(seen: string): void {
  confirming.value = false
  void replace(seen)
}
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const output = computed(() => failure.value?.params.output ?? '')
const recoveries = useClaudeCodeRecoveries(failure, lostEntries)
</script>

<template>
  <div class="claude-code">
    <section class="connection" :aria-label="t('claudecode.title')">
      <div class="heading">
        <ClaudeMark :size="30" />
        <div class="name">
          <h2>{{ t('claudecode.title') }}</h2>
          <span
            role="status"
            :class="{ connected: agentConnected, attention: needsAttention || isCliMissing }"
          >
            {{ statusText }}
          </span>
        </div>
        <button
          v-if="!isCliMissing"
          type="button"
          name="claude-code-toggle"
          :class="{ primary: state === 'not_registered' }"
          :disabled="busy || !canToggle"
          @click="onToggleClick"
        >
          {{ buttonText }}
        </button>
      </div>
      <p class="about">{{ t('claudecode.about') }}</p>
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
    </section>
    <SeveralAgentsSection />
    <AgentClientsSection />
  </div>
</template>

<style scoped>
.claude-code {
  display: grid;
  gap: 22px;
}

.connection {
  display: grid;
  gap: 14px;
}

.heading {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  align-items: center;
}

.name {
  display: grid;
  flex: 1 1 200px;
  gap: 1px;
  min-width: 0;
}

.name span,
.about {
  color: var(--text-muted);
}

.name .connected {
  color: var(--agent);
}

.name .attention {
  color: var(--danger);
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { ClaudeCodeRecovery, ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'
import ClaudeCodeCommand from './ClaudeCodeCommand.vue'

const props = defineProps<{
  registration: ClaudeCodeRegistration | null
  failureText: string
  output: string
  /** How to get out of failed replacements by hand. */
  recoveries: ClaudeCodeRecovery[]
  busy: boolean
  clipboard: TerminalClipboard
}>()
const emit = defineEmits<{ checkAgain: []; dismiss: [command: string] }>()

const { t } = useI18n()

const known = computed(() => (props.registration?.cliFound ? props.registration : null))
const unknown = computed(() => (known.value?.state === 'unknown' ? known.value : null))
const manualCommand = computed(() =>
  props.registration?.cliFound === false || unknown.value
    ? (props.registration?.manualCommand ?? '')
    : '',
)
const manualIntro = computed(() => t(unknown.value ? 'claudecode.manual' : 'claudecode.cliMissing'))
const conflict = computed(() => {
  const found = known.value
  if (found?.state === 'other_command') {
    return t('claudecode.otherCommand', { command: found.foundCommand })
  }
  if (found?.state !== 'other_scope') return ''
  return t('claudecode.otherScope', { scope: found.foundScope })
})
const missingRelay = computed(() =>
  props.registration?.relayPath === '' ? props.registration.relaySearched : '',
)
const shown = computed(
  () =>
    !!(
      manualCommand.value ||
      unknown.value ||
      conflict.value ||
      missingRelay.value ||
      props.failureText ||
      props.recoveries.length
    ),
)
</script>

<template>
  <div v-if="shown" class="notice">
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <pre v-if="output" data-output>{{ output }}</pre>
    <p v-if="conflict" data-conflict>{{ conflict }}</p>
    <slot />
    <template v-if="unknown">
      <p>{{ t('claudecode.unknown', { command: unknown.queryCommand }) }}</p>
      <pre data-query>{{ unknown.output || unknown.problem }}</pre>
    </template>
    <p v-if="missingRelay">{{ t('claudecode.relayMissing', { searched: missingRelay }) }}</p>
    <ClaudeCodeCommand
      v-if="manualCommand"
      :key="manualCommand"
      :intro="manualIntro"
      :command="manualCommand"
      :clipboard="clipboard"
    />
    <ClaudeCodeCommand
      v-for="recovery in recoveries"
      :key="recovery.command"
      :intro="recovery.intro"
      :command="recovery.command"
      :dismissible="recovery.dismissible"
      :clipboard="clipboard"
      @dismiss="emit('dismiss', recovery.command)"
    />
    <button type="button" name="claude-code-check" :disabled="busy" @click="emit('checkAgain')">
      {{ t('claudecode.checkAgain') }}
    </button>
  </div>
</template>

<style scoped>
.notice {
  display: grid;
  gap: 10px;
  justify-items: start;
}

pre {
  width: 100%;
  max-height: 160px;
  margin: 0;
  overflow: auto;
  font: 400 12px / 1.5 var(--font-terminal);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  user-select: text;
}
</style>

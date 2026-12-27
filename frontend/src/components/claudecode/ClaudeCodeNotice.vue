<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'

const props = defineProps<{
  registration: ClaudeCodeRegistration | null
  failureText: string
  output: string
  busy: boolean
  clipboard: TerminalClipboard
}>()
const emit = defineEmits<{ checkAgain: [] }>()

const { t } = useI18n()
const copied = ref(false)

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
      props.failureText
    ),
)

async function onCopyCommandClick(): Promise<void> {
  await props.clipboard.write(manualCommand.value)
  copied.value = true
}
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
    <template v-if="manualCommand">
      <p>{{ manualIntro }}</p>
      <pre data-command>{{ manualCommand }}</pre>
      <button type="button" name="claude-code-copy" @click="onCopyCommandClick">
        {{ t(copied ? 'claudecode.copied' : 'claudecode.copy') }}
      </button>
    </template>
    <button type="button" name="claude-code-check" :disabled="busy" @click="emit('checkAgain')">
      {{ t('claudecode.checkAgain') }}
    </button>
  </div>
</template>

<style scoped>
/* Floats over the window, so the terminal keeps its size. */
.notice {
  position: absolute;
  top: 100%;
  right: 8px;
  z-index: 10;
  display: grid;
  gap: 8px;
  justify-items: start;
  width: min(480px, calc(100vw - 16px));
  padding: 12px;
  background: var(--surface-raised);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text);
}

p {
  margin: 0;
  overflow-wrap: anywhere;
}

pre {
  width: 100%;
  max-height: 160px;
  margin: 0;
  overflow: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  user-select: text;
}

.failure {
  color: var(--danger);
}
</style>

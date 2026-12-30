<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { ChatFailure } from '../../types/chat/chat'
import CommandToCopy from '../claudecode/CommandToCopy.vue'

/** Why the last answer ended early, and the way on. */
const props = defineProps<{
  failure: ChatFailure
  /** False while the agent cannot work in the chosen tab. The field says why. */
  canRetry: boolean
  clipboard: TerminalClipboard
}>()
const emit = defineEmits<{ retry: []; startNew: [] }>()

const { t } = useI18n()
/** These have a text that says it all. The others need the words of Claude Code. */
const explained = ['stopped', 'signed_out', 'offline', 'forgotten', 'foreign_tool', 'not_connected', 'model_unavailable']
const detail = computed(() =>
  explained.includes(props.failure.kind) ? '' : props.failure.detail,
)
const wayOn = computed(() => {
  if (props.failure.kind === 'stopped' || props.failure.kind === 'foreign_tool') return null
  return props.failure.kind === 'forgotten' ? 'startNew' : 'retry'
})
</script>

<template>
  <p v-if="failure.kind === 'stopped'" class="stopped">{{ t('chat.failures.stopped') }}</p>
  <section v-else>
    <p>{{ t(`chat.failures.${failure.kind}`) }}</p>
    <p v-if="detail" class="detail">{{ detail }}</p>
    <CommandToCopy v-if="failure.kind === 'signed_out'" command="claude" :clipboard="clipboard" />
    <button
      v-if="wayOn === 'retry'"
      type="button"
      class="small"
      name="retry"
      :disabled="!canRetry"
      @click="emit('retry')"
    >
      {{ t('chat.retry') }}
    </button>
    <button
      v-else-if="wayOn === 'startNew'"
      type="button"
      class="small"
      name="start-new"
      @click="emit('startNew')"
    >
      {{ t('chat.startNew') }}
    </button>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 8px;
  justify-items: start;
  padding: 10px;
  border: 1px solid var(--danger);
  border-radius: 9px;
  background: var(--surface-failure);
}

.stopped,
.detail {
  color: var(--text-muted);
}

.detail {
  font-size: 12px;
  white-space: pre-wrap;
  user-select: text;
}
</style>

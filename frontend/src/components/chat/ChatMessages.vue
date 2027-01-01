<script setup lang="ts">
import { computed, inject, toRef, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { holdsUp } from '../../composables/chat/useChatApprovals'
import { useChatDatabases } from '../../composables/chat/useChatDatabases'
import { useRequestReveal } from '../../composables/chat/useRequestReveal'
import { useSessionReveal } from '../../composables/chat/useSessionReveal'
import { useSpokenAnswer } from '../../composables/chat/useSpokenAnswer'
import { useStickToEnd } from '../../composables/chat/useStickToEnd'
import type { AgentTeam } from '../../composables/chatagents/useAgentViews'
import { databaseServiceKey } from '../../services/database/databaseService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { ChatItem, ChatSnapshot } from '../../types/chat/chat'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import AgentsPauseNote from '../chatagents/AgentsPauseNote.vue'
import EmptyAgentHint from '../chatagents/EmptyAgentHint.vue'
import ChatApproval from './ChatApproval.vue'
import ChatFailureNote from './ChatFailure.vue'
import ChatItemLine from './ChatItemLine.vue'

/** What was said and done, and what the answer waits for. */
const props = defineProps<{
  chat: ChatSnapshot
  requests: readonly ApprovalRequest[]
  canRetry: boolean
  /** The agents, when the chat has several. */
  team: AgentTeam | null
  clipboard: TerminalClipboard
  /** How much of the end is covered, in pixels. The last words stay above it. */
  covered?: number
}>()
const emit = defineEmits<{
  retry: []
  startNew: []
  selectAgent: [number: ChatAgentNumber]
  reopenAgent: [number: ChatAgentNumber]
  goOn: []
}>()

const { t } = useI18n()
const { canReveal, reveal } = useSessionReveal()
const requestReveal = useRequestReveal()
const databases = useChatDatabases(inject(databaseServiceKey, null), () => props.chat.items)
const spoken = useSpokenAnswer(toRef(props, 'chat'))
const goToEnd = useStickToEnd(useTemplateRef<HTMLElement>('log'), () => [
  props.chat.revision,
  props.requests.length,
  props.team?.isPaused,
  props.covered,
])

const canShow = (item: ChatItem) =>
  item.kind === 'query' ? databases.canOpen(item) : canReveal(item.sessionId)
const show = (item: ChatItem) =>
  item.kind === 'query' ? databases.open(item) : void reveal(item.sessionId)
/** A command or query that waits shows as its request, not twice. */
const isAsked = (item: ChatItem) =>
  ['command', 'query'].includes(item.kind) &&
  props.requests.some((request) => holdsUp(request, item))
/** A text that was cut off and begun again is empty for a moment. */
const isEmpty = ({ text, tool, attachments }: ChatItem) =>
  text === '' && tool === '' && !attachments.length
const items = computed(() => props.chat.items.filter((item) => !isEmpty(item) && !isAsked(item)))
const isWriting = computed(() => {
  const last = props.chat.items.at(-1)
  return last?.kind === 'agent' && last.state === 'running' && last.text !== ''
})
const progress = computed(() => {
  const { turn } = props.chat
  const isPlain = turn === 'idle' || (turn === 'working' && isWriting.value)
  return isPlain || props.requests.length ? '' : t(`chat.turns.${turn}`)
})

defineExpose({ goToEnd })
</script>

<template>
  <!-- What is being written is not read out piece by piece: the status below says it whole. -->
  <!-- biome-ignore lint/a11y/noNoninteractiveTabindex: without it the keyboard cannot scroll the list -->
  <div ref="log" class="log" :style="{ '--covered': `${covered ?? 0}px` }" role="log" aria-live="off" tabindex="0" :aria-label="t('chat.messages')">
    <template v-if="!chat.items.length">
      <EmptyAgentHint v-if="team" :team="team" />
      <p v-else class="hint">{{ t('chat.hint') }}</p>
    </template>
    <ChatItemLine
      v-for="item in items"
      :key="item.position"
      :class="item.kind"
      :item="item"
      :can-show="canShow(item)"
      :database-name="databases.nameOf(item.connectionId)"
      :team="team"
      :clipboard="clipboard"
      @show="show(item)"
      @select-agent="emit('selectAgent', $event)"
      @reopen-agent="emit('reopenAgent', $event)"
    />
    <ChatApproval
      v-for="request in requests"
      :key="request.id"
      :request="request"
      :can-show="requestReveal.canReveal(request)"
      @show="requestReveal.reveal(request)"
    />
    <p v-if="progress" class="progress">{{ progress }}</p>
    <ChatFailureNote
      v-if="chat.failure"
      :failure="chat.failure"
      :can-retry="canRetry"
      :clipboard="clipboard"
      @retry="emit('retry')"
      @start-new="emit('startNew')"
    />
    <AgentsPauseNote v-if="team?.isPaused" @go-on="emit('goOn')" />
  </div>
  <p class="spoken" role="status">{{ spoken }}</p>
</template>

<style scoped>
.log {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 12px;
  min-height: 0;
  padding: 14px 14px calc(14px + var(--covered));
  overflow: hidden auto;
}

/* A flex item would shrink instead of making the list scroll. */
.log > * {
  flex: none;
}

/* One step after the other. */
.command + .command,
.query + .query,
.tool + .tool {
  margin-top: -8px;
}

.hint,
.progress {
  color: var(--text-muted);
}

.hint {
  line-height: 1.5;
}

.progress {
  animation: breathe 1.6s ease-in-out infinite alternate;
}

@keyframes breathe {
  from {
    opacity: 1;
  }

  to {
    opacity: 0.6;
  }
}

@media (prefers-reduced-motion: reduce) {
  .progress {
    animation: none;
  }
}

.spoken {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}
</style>

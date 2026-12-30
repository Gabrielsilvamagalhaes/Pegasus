<script setup lang="ts">
import { computed, nextTick, ref, toRef, useTemplateRef } from 'vue'
import { useAllowedHosts } from '../../composables/agentaccess/useAllowedHosts'
import { useChatApprovals } from '../../composables/chat/useChatApprovals'
import { useChatPlace } from '../../composables/chat/useChatPlace'
import { useChatReadiness } from '../../composables/chat/useChatReadiness'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentAccessService } from '../../services/agentaccess/agentAccessService'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { ChatService } from '../../services/chat/chatService'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { PolicyService } from '../../services/policy/policyService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import { useChatStore } from '../../stores/chat/useChatStore'
import { useClaudeCodeStore } from '../../stores/claudecode/useClaudeCodeStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { ChatId } from '../../types/chat/chat'
import ChatComposer from './ChatComposer.vue'
import ChatHeader from './ChatHeader.vue'
import ChatMessages from './ChatMessages.vue'
import ChatModeChoice from './ChatModeChoice.vue'
import ChatSetup from './ChatSetup.vue'
import EarlierChats from './EarlierChats.vue'

const props = defineProps<{
  service: ChatService
  claudeCode: ClaudeCodeService
  approvals: ApprovalService
  access: AgentAccessService
  policies: PolicyService | null
  clipboard: TerminalClipboard
}>()

const textOf = useFailureText()
const panel = useChatPanelStore()
const store = useChatStore()
const claudeCode = useClaudeCodeStore().registrationOf(props.claudeCode)
const { chat, failure, isBusy, ...conversation } = store.conversationOf(props.service)
const { stage, isChecking, check } = useChatReadiness(claudeCode, props.service)
const { registration } = claudeCode
const place = useChatPlace(toRef(store, 'choice'), useAllowedHosts(props.access))
const { options, current } = place
const requests = useChatApprovals(props.approvals, chat)
const messages = useTemplateRef<InstanceType<typeof ChatMessages>>('messages')
const isListOpen = ref(false)

/** A chat that has something to show is shown, whatever Claude Code would say now. */
const openStep = computed(() =>
  stage.value === 'ready' || chat.value?.items.length ? null : stage.value,
)
/** Null where the agent cannot work, so there is nothing to approve. */
const workingHostId = computed(() =>
  current.value && !current.value.obstacle ? place.address().hostId : null,
)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const setupFailure = computed(() =>
  claudeCode.failure.value ? textOf(claudeCode.failure.value) : '',
)

async function send(text: string): Promise<boolean> {
  const isSent = await conversation.send({ text, ...place.address() })
  await nextTick()
  if (isSent) messages.value?.goToEnd()
  return isSent
}
async function onSend(): Promise<void> {
  const text = store.draft
  // What was typed since then stays, and so does everything when nothing was sent.
  if ((await send(text)) && store.draft === text) store.draft = ''
}
function onRetry(): void {
  const asked = chat.value?.items.findLast(({ kind }) => kind === 'user')
  if (asked) void send(asked.text)
}
function onStartNew(): void {
  isListOpen.value = false
  panel.isFieldWanted = true
  void conversation.startNew()
}
async function onOpen(id: ChatId): Promise<void> {
  if (!(await conversation.open(id))) return
  isListOpen.value = false
  await nextTick()
  messages.value?.goToEnd()
}
</script>

<template>
  <ChatHeader
    :title="chat?.title ?? ''"
    :is-list-open="isListOpen"
    @toggle-list="isListOpen = !isListOpen"
    @start-new="onStartNew"
    @close="panel.isOpen = false"
  />
  <EarlierChats
    v-if="isListOpen"
    :service="service"
    :open-id="chat?.id ?? ''"
    :remove="conversation.remove"
    @open="onOpen"
  />
  <ChatSetup
    v-else-if="openStep"
    :stage="openStep"
    :registration="registration"
    :failure-text="setupFailure"
    :is-checking="isChecking"
    :clipboard="clipboard"
    @connect="claudeCode.toggle"
    @check="check"
  />
  <template v-else-if="chat">
    <ChatMessages
      ref="messages"
      :chat="chat"
      :requests="requests"
      :can-retry="!current?.obstacle"
      :clipboard="clipboard"
      @retry="onRetry"
      @start-new="onStartNew"
    />
    <ChatComposer
      v-model:draft="store.draft"
      v-model:choice="store.choice"
      :turn="chat.turn"
      :context="chat.context"
      :is-sending="isBusy"
      :options="options"
      :current="current"
      :failure-text="failureText"
      :read-skills="() => service.skills()"
      @send="onSend"
      @stop="conversation.stop"
    >
      <ChatModeChoice
        v-if="policies && workingHostId && current"
        :service="policies"
        :host-id="workingHostId"
        :host-name="current.name"
      />
    </ChatComposer>
  </template>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, toRef, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAllowedHosts } from '../../composables/agentaccess/useAllowedHosts'
import { useChatApprovals } from '../../composables/chat/useChatApprovals'
import { useChatPlace } from '../../composables/chat/useChatPlace'
import { useChatReadiness } from '../../composables/chat/useChatReadiness'
import { useAgentsBar } from '../../composables/chatagents/useAgentsBar'
import { useAgentTeam } from '../../composables/chatagents/useAgentTeam'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentAccessService } from '../../services/agentaccess/agentAccessService'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { ChatEngineStorage } from '../../services/chat/chatEngineStorage'
import type { ChatService } from '../../services/chat/chatService'
import type { AgentsBarStorage } from '../../services/chatagents/agentsBarStorage'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { PolicyService } from '../../services/policy/policyService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import { useChatEngineStore } from '../../stores/chat/useChatEngineStore'
import { useChatStore } from '../../stores/chat/useChatStore'
import { useClaudeCodeStore } from '../../stores/claudecode/useClaudeCodeStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { ChatId } from '../../types/chat/chat'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import AgentsBar from '../chatagents/AgentsBar.vue'
import AgentsBarButtons from '../chatagents/AgentsBarButtons.vue'
import CloseAgentDialog from '../chatagents/CloseAgentDialog.vue'
import ChatComposer from './ChatComposer.vue'
import ChatEngineChoice from './ChatEngineChoice.vue'
import ChatHeader from './ChatHeader.vue'
import ChatMessages from './ChatMessages.vue'
import ChatModeChoice from './ChatModeChoice.vue'
import ChatSetup from './ChatSetup.vue'
import EarlierChats from './EarlierChats.vue'

const props = defineProps<{
  service: ChatService
  engineStorage: ChatEngineStorage | null
  claudeCode: ClaudeCodeService
  approvals: ApprovalService
  access: AgentAccessService
  policies: PolicyService | null
  agents: ChatAgentsService | null
  /** Without it the bar of the agents looks as usual each time. */
  agentsBar: AgentsBarStorage | null
  clipboard: TerminalClipboard
}>()

const { t } = useI18n()
const textOf = useFailureText()
const panel = useChatPanelStore()
const store = useChatStore()
const engines = useChatEngineStore()
engines.keepIn(props.engineStorage)
const claudeCode = useClaudeCodeStore().registrationOf(props.claudeCode)
const { chat, failure, isBusy, ...conversation } = store.conversationOf(props.service)
const { stage, isChecking, check } = useChatReadiness(claudeCode, props.service)
const { registration } = claudeCode
const place = useChatPlace(toRef(store, 'choice'), useAllowedHosts(props.access))
const { options, current } = place
const requests = useChatApprovals(props.approvals, chat)
const agentTeam = useAgentTeam(props.agents, conversation, props.approvals)
const { team, closing } = agentTeam
const { bar, toggle: toggleBar, chooseLook } = useAgentsBar(props.agentsBar)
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
  const isSent = await conversation.send({ text, ...place.address(), ...engines.engine })
  await nextTick()
  if (isSent) messages.value?.goToEnd()
  return isSent
}
async function onSend(): Promise<void> {
  const text = store.draft
  const agent = chat.value?.agent
  if ((await send(text)) && agent) store.clearDraft(agent, text)
}
function onRetry(): void {
  const asked = chat.value?.items.findLast(({ kind }) => kind === 'user' || kind === 'from_agent')
  // What another agent asked must not come again as if the user had.
  if (asked) void send(asked.kind === 'user' ? asked.text : t('chatagents.retry'))
}
function onStartNew(): void {
  isListOpen.value = false
  panel.isFieldWanted = true
  void conversation.startNew()
}
function onOpenAgent(): void {
  isListOpen.value = false
  panel.isFieldWanted = true
  void agentTeam.open()
}
function onSelectAgent(number: ChatAgentNumber): void {
  isListOpen.value = false
  void agentTeam.select(number)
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
  >
    <AgentsBarButtons
      v-if="team"
      :team="team"
      :bar="bar"
      @toggle="toggleBar"
      @choose-look="chooseLook"
    />
  </ChatHeader>
  <AgentsBar
    v-if="team && bar.isShown"
    :team="team"
    :look="bar.look"
    @open="onOpenAgent"
    @select="onSelectAgent"
    @close="agentTeam.close"
  />
  <CloseAgentDialog
    v-if="closing"
    :name="closing.name"
    @keep="agentTeam.keep"
    @confirm="agentTeam.confirmClose"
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
    <!-- Keyed: each agent has its own end to stay at, and its own answers to read out. -->
    <ChatMessages
      ref="messages"
      :key="chat.agent"
      :chat="chat"
      :requests="requests"
      :can-retry="!current?.obstacle"
      :team="team"
      :clipboard="clipboard"
      @retry="onRetry"
      @start-new="onStartNew"
      @select-agent="onSelectAgent"
      @go-on="agentTeam.letGoOn"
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
      :placeholder="team?.front ? t('chatagents.placeholder', { name: team.front.name }) : ''"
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
      <template #engine><ChatEngineChoice :service="service" /></template>
    </ChatComposer>
  </template>
</template>

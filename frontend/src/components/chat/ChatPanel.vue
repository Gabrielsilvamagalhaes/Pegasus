<script setup lang="ts">
import { computed, nextTick, ref, toRef, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAllowedHosts } from '../../composables/agentaccess/useAllowedHosts'
import { useChatApprovals } from '../../composables/chat/useChatApprovals'
import { useChatAttachments } from '../../composables/chat/useChatAttachments'
import { useChatPlace } from '../../composables/chat/useChatPlace'
import { useChatReadiness } from '../../composables/chat/useChatReadiness'
import { useChatSending } from '../../composables/chat/useChatSending'
import { useWaitingMessages } from '../../composables/chat/useWaitingMessages'
import { useAgentsBar } from '../../composables/chatagents/useAgentsBar'
import { useAgentTeam } from '../../composables/chatagents/useAgentTeam'
import { useEarlierChatOpening } from '../../composables/chatagents/useEarlierChatOpening'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentAccessService } from '../../services/agentaccess/agentAccessService'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { AttachmentService } from '../../services/chat/attachmentService'
import type { ChatEngineStorage } from '../../services/chat/chatEngineStorage'
import type { ChatService } from '../../services/chat/chatService'
import type { AgentsBarStorage } from '../../services/chatagents/agentsBarStorage'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { PolicyService } from '../../services/policy/policyService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import { useChatAttachmentStore } from '../../stores/chat/useChatAttachmentStore'
import { useChatEngineStore } from '../../stores/chat/useChatEngineStore'
import { useChatStore } from '../../stores/chat/useChatStore'
import { useClaudeCodeStore } from '../../stores/claudecode/useClaudeCodeStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import AgentsBar from '../chatagents/AgentsBar.vue'
import AgentsBarButtons from '../chatagents/AgentsBarButtons.vue'
import CloseAgentDialog from '../chatagents/CloseAgentDialog.vue'
import EndAgentsDialog from '../chatagents/EndAgentsDialog.vue'
import RestingAgentsStrip from '../chatagents/RestingAgentsStrip.vue'
import ReturnedAgentsNote from '../chatagents/ReturnedAgentsNote.vue'
import AttachButton from './AttachButton.vue'
import AttachmentPreview from './AttachmentPreview.vue'
import ChatAttachments from './ChatAttachments.vue'
import ChatComposer from './ChatComposer.vue'
import ChatDropArea from './ChatDropArea.vue'
import ChatEngineChoice from './ChatEngineChoice.vue'
import ChatHeader from './ChatHeader.vue'
import ChatMessages from './ChatMessages.vue'
import ChatModeChoice from './ChatModeChoice.vue'
import ChatSetup from './ChatSetup.vue'
import EarlierChats from './EarlierChats.vue'
import WaitingMessages from './WaitingMessages.vue'

const props = defineProps<{
  service: ChatService
  /** Without it no files can be attached. */
  attachmentService: AttachmentService | null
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
useChatEngineStore().keepIn(props.engineStorage)
const claudeCode = useClaudeCodeStore().registrationOf(props.claudeCode)
const { chat, failure, isBusy, ...conversation } = store.conversationOf(props.service)
const { stage, isChecking, check } = useChatReadiness(claudeCode, props.service)
const { registration } = claudeCode
const place = useChatPlace(toRef(store, 'choice'), useAllowedHosts(props.access))
const { options, current } = place
const requests = useChatApprovals(props.approvals, chat)
const attachments = useChatAttachments(props.attachmentService, () => chat.value?.agent ?? 1)
const { tray, isAttaching } = attachments
const sent = useChatAttachmentStore()
const agentTeam = useAgentTeam(
  props.agents,
  conversation,
  props.approvals,
  attachments.forgetAgent,
)
const { team, working, resting, goOnFailure, closing, engine: frontEngine } = agentTeam
const { engine } = frontEngine
const earlier = useEarlierChatOpening(props.agents, { ...conversation, failure })
const { asking } = earlier
const { bar, toggle: toggleBar, chooseLook } = useAgentsBar(props.agentsBar)
const { sendDraft, retry } = useChatSending({ chat, send: conversation.send }, place, engine, () =>
  messages.value?.goToEnd(),
)
const messages = useTemplateRef<InstanceType<typeof ChatMessages>>('messages')
const isListOpen = ref(false)
const { waiting, edit, remove, sendNow } = useWaitingMessages(props.service, {
  chat,
  ...conversation,
})
const covered = ref(0)

/** A chat that has something to show is shown, whatever Claude Code would say now. */
const openStep = computed(() =>
  stage.value === 'ready' || chat.value?.items.length ? null : stage.value,
)
/** Null where the agent cannot work, so there is nothing to approve. */
const workingHostId = computed(() =>
  current.value && !current.value.obstacle ? place.address().hostId : null,
)
const failureText = computed(() => {
  const last = failure.value ?? goOnFailure.value
  return last ? textOf(last) : ''
})
const setupFailure = computed(() =>
  claudeCode.failure.value ? textOf(claudeCode.failure.value) : '',
)

async function onAttach(): Promise<void> {
  await attachments.choose()
  panel.isFieldWanted = true
}
function onStop(): void {
  // The button goes away with the answer.
  panel.isFieldWanted = true
  void conversation.stop()
}
function onPreviewClose(): void {
  sent.seen = null
  panel.isFieldWanted = true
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
function onReopenAgent(number: ChatAgentNumber): void {
  panel.isFieldWanted = true
  void agentTeam.reopen(number)
}
async function onOpen(opening: Promise<boolean>): Promise<void> {
  if (!(await opening)) return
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
  <EndAgentsDialog
    v-if="asking"
    :working="working"
    @keep="earlier.keep"
    @confirm="onOpen(earlier.confirm())"
  />
  <AttachmentPreview
    v-if="sent.seen"
    :file="sent.seen"
    :picture="sent.pictureOf(sent.seen.id)"
    @close="onPreviewClose"
  />
  <EarlierChats
    v-if="isListOpen"
    :service="service"
    :open-id="chat?.id ?? ''"
    :remove="conversation.remove"
    :has-agents="team !== null"
    @open="(id) => onOpen(earlier.open(id))"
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
      :covered="covered"
      @retry="retry"
      @start-new="onStartNew"
      @select-agent="onSelectAgent"
      @reopen-agent="onReopenAgent"
      @go-on="agentTeam.letGoOn"
    />
    <RestingAgentsStrip
      v-if="resting"
      :resting="resting"
      @go-on="agentTeam.letGoOn"
      @dismiss="agentTeam.dismissResting"
    />
    <ReturnedAgentsNote v-else-if="team?.cameBack.length" :agents="team.cameBack" />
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
      :has-files="tray.files.length > 0"
      :is-attaching="isAttaching"
      @paste="attachments.paste"
      @send="sendDraft"
      @stop="onStop"
    >
      <template #above>
        <WaitingMessages
          v-model:covered="covered"
          :messages="waiting"
          :is-asking="requests.length > 0"
          @edit="edit"
          @remove="remove"
          @send-now="sendNow"
        />
      </template>
      <ChatModeChoice
        v-if="policies && workingHostId && current"
        :service="policies"
        :host-id="workingHostId"
        :host-name="current.name"
      />
      <template #engine>
        <ChatEngineChoice :service="service" :engine="engine" @choose="frontEngine.choose" />
      </template>
      <template #files><ChatAttachments :attachments="attachments" /></template>
      <template #attach>
        <AttachButton v-if="attachments.isOffered" @click="onAttach" />
      </template>
    </ChatComposer>
    <ChatDropArea v-if="attachments.isOffered" />
  </template>
</template>

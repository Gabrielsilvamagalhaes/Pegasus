<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSettledOnScreen } from '../../composables/approval/useSettledOnScreen'
import { useSessionAgentName } from '../../composables/chatagents/useSessionAgentName'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { HandBackBlock } from '../../types/takeover/terminalControl'
import ApprovalActions from './ApprovalActions.vue'
import ApprovalText from './ApprovalText.vue'
import { viewOfKind } from './approvalKinds'

const props = defineProps<{
  request: ApprovalRequest
  hostName: string
  /** Whether the tab is on screen and nothing covers it. */
  shown: boolean
  /** Where the tab stands among those beside it. */
  place?: string
  answering: boolean
  failure: CallFailure | null
  /** Why the agent cannot go on in the terminal of the user yet, if it needs that. */
  blocked: HandBackBlock
}>()
const emit = defineEmits<{
  /** With which screen was shown, for a request that `hasScreen`. */
  approve: [screenVersion: number | null]
  always: []
  deny: [message: string]
}>()

const { t } = useI18n()
const textOf = useFailureText()
const settled = useSettledOnScreen(
  () => props.shown,
  () => props.place ?? '',
)
const isRead = ref(false)
const screenVersion = ref<number | null>(null)

// A kind this window does not know can be denied only.
const view = computed(() => viewOfKind(props.request.kind))
const canApprove = computed(
  () =>
    view.value !== null &&
    settled.value &&
    isRead.value &&
    !props.answering &&
    !props.request.isApproved,
)
const agentName = useSessionAgentName(() => props.request.sessionId)
const title = computed(() => {
  if (view.value && props.request.isApproved) return t('approval.onceFree.title')
  const agent = agentName.value || t('approval.agent')
  return t(view.value?.title ?? 'approval.unknownKind', { agent })
})
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
const titleId = computed(() => `approval-${props.request.id}`)

const returnText = computed(() => {
  if (!props.request.returnsTerminal) return ''
  return t(props.blocked ? `takeover.blocked.${props.blocked}` : 'takeover.approval')
})
/** What the user has to know beside why the terminal is not free. */
const laterText = computed(() => {
  if (props.request.isApproved) return t('approval.onceFree.approved')
  return props.blocked ? t('approval.onceFree.offer') : ''
})
</script>

<template>
  <!--
    The agent chooses when this appears, so it never takes the focus, has no
    form that Enter could submit and no shortcut: the user goes to a button.
  -->
  <section class="approval" :class="{ whole: request.hasScreen }" :aria-labelledby="titleId">
    <h2 :id="titleId" role="alert">{{ title }}</h2>
    <p v-if="request.reason">{{ t(`approval.reasons.${request.reason}`) }}</p>
    <component
      :is="view?.body ?? ApprovalText"
      :request="request"
      :shown="shown"
      @read="isRead = $event"
      @version="screenVersion = $event"
    />
    <p v-if="laterText" class="later" role="status">{{ laterText }}</p>
    <p v-if="returnText" class="return" role="status">{{ returnText }}</p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <ApprovalActions
      :host-name="hostName"
      :no-always="request.noAlways"
      :can-approve="canApprove"
      :can-deny="!answering || request.isApproved"
      :approved="request.isApproved"
      :may-vary="request.mayVary"
      :compact="request.hasChanges || request.hasScreen || !!view?.isLong"
      @approve="emit('approve', screenVersion)"
      @always="emit('always')"
      @deny="emit('deny', $event)"
    />
  </section>
</template>

<style scoped>
/* At the end of the terminal, where the command would run. What it asks is of the
   agent, so it has its color. */
.approval {
  --text-muted: var(--text-approval);

  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: 100%;
  padding: 14px 18px;
  overflow-y: auto;
  border-top: 3px solid var(--agent);
  background: var(--surface-approval);
}

/* A whole screen needs the room more than what stands around it. */
.whole {
  gap: 9px;
  padding-block: 12px;
}

/* An open file gives way: the command and the buttons stand in view without scrolling.
   44px is the bar of the session, which stays in a low window. */
:global(.terminal:has(> .overlays > .approval)) {
  min-height: min(340px, 100% - 44px);
}

:global(.panel:has(> .terminal > .overlays > .approval) > section) {
  overflow: hidden;
}

.later {
  font-weight: 600;
}

h2 {
  flex: none;
  font-size: 16px;
}

/* How long a command is stands beside the title. */
.approval > :deep(.size) {
  position: absolute;
  top: 17px;
  right: 18px;
}

.approval:has(> .size) h2 {
  padding-right: 170px;
}

@media (max-width: 760px) {
  .approval {
    padding: 12px 14px;
  }

  .approval > :deep(.size) {
    top: 15px;
    right: 14px;
  }
}

/* Beside other terminals. */
@container terminal-layers (max-width: 420px) {
  .approval > :deep(.size) {
    position: static;
  }

  .approval:has(> .size) h2 {
    padding-right: 0;
  }
}

/* The smallest window: over the bar of the session too, which stays as tall. */
@media (max-height: 460px) {
  .approval {
    bottom: -35px;
    gap: 8px;
    max-height: calc(100% + 35px);
    padding: 8px 14px;
  }

  .approval > :deep(.size) {
    top: 11px;
  }
}
</style>

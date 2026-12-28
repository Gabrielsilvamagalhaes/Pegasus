<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSettledOnScreen } from '../../composables/approval/useSettledOnScreen'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import ApprovalActions from './ApprovalActions.vue'
import ApprovalText from './ApprovalText.vue'
import { viewOfKind } from './approvalKinds'

const props = defineProps<{
  request: ApprovalRequest
  hostName: string
  /** Whether the tab is on screen and nothing covers it. */
  shown: boolean
  answering: boolean
  failure: CallFailure | null
}>()
/** An approval of a request for a tab says which one the user chose, empty for others. */
const emit = defineEmits<{
  approve: [tab: TerminalSessionId]
  always: []
  deny: [message: string]
}>()

const { t } = useI18n()
const textOf = useFailureText()
const settled = useSettledOnScreen(() => props.shown)
const isRead = ref(false)
const chosenTab = ref<TerminalSessionId>('')

// A kind this window does not know can be denied only.
const view = computed(() => viewOfKind(props.request.kind))
const canApprove = computed(
  () => view.value !== null && settled.value && isRead.value && !props.answering,
)
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
const titleId = computed(() => `approval-${props.request.id}`)

function onBodyRead(isAllRead: boolean, tab: TerminalSessionId = ''): void {
  isRead.value = isAllRead
  chosenTab.value = tab
}
</script>

<template>
  <!--
    The agent chooses when this appears, so it never takes the focus, has no
    form that Enter could submit and no shortcut: the user goes to a button.
  -->
  <section class="approval" :aria-labelledby="titleId">
    <h2 :id="titleId" role="alert">{{ t(view?.title ?? 'approval.unknownKind') }}</h2>
    <p v-if="request.reason">{{ t(`approval.reasons.${request.reason}`) }}</p>
    <component
      :is="view?.body ?? ApprovalText"
      :request="request"
      :shown="shown"
      @read="onBodyRead"
    />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <ApprovalActions
      :host-name="hostName"
      :no-always="request.noAlways"
      :can-approve="canApprove"
      :can-deny="!answering"
      @approve="emit('approve', chosenTab)"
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

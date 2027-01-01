<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useScreenToApprove } from '../../composables/inputapproval/useScreenToApprove'
import { useFailureText } from '../../composables/useFailureText'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { injectRequired } from '../../services/injectRequired'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { InputQuestion } from '../../types/inputapproval/inputQuestion'
import ApprovalText from '../approval/ApprovalText.vue'
import AuditCommand from '../audit/AuditCommand.vue'
import DrawnScreen from './DrawnScreen.vue'
import InputSubmits from './InputSubmits.vue'
import ScreenPlace from './ScreenPlace.vue'

/** An input for a program that draws on the whole screen, such as vim or htop (issue #35). */
const props = defineProps<{
  /** The request, with what is typed in place of its parts. */
  typed: ApprovalRequest
  question: InputQuestion
  shown: boolean
}>()
const emit = defineEmits<{
  /** Whether the input and the screen were in view, and the program stayed where it was. */
  read: [isRead: boolean]
  /** Which screen that was, for ApprovalService.approveScreen. */
  version: [version: number]
}>()

const { t } = useI18n()
const textOf = useFailureText()
const { screen, hasJustMoved, failure } = useScreenToApprove(
  injectRequired(approvalServiceKey),
  props.typed.id,
  () => props.shown,
)
const isTypedRead = ref(false)
const isScreenRead = ref(false)
const isRead = computed(() => isTypedRead.value && isScreenRead.value && !hasJustMoved.value)
watch(isRead, (now) => emit('read', now))
watch(
  () => screen.value?.version,
  (version) => version !== undefined && emit('version', version),
)
const hidesSomething = computed(() => props.question.text.some(({ escaped }) => escaped))
</script>

<template>
  <div class="both" :class="{ plain: !hidesSomething }">
    <div data-input="typed">
      <p>{{ t('inputapproval.typed') }}</p>
      <ApprovalText :request="typed" :shown="shown" @read="isTypedRead = $event" />
    </div>
    <div data-input="command">
      <p>{{ t('inputapproval.command') }}</p>
      <AuditCommand :parts="question.command" />
    </div>
  </div>
  <div class="submits">
    <InputSubmits :keys="question.keys" />
    <p class="warning" data-field="unread"><strong>{{ t('inputapproval.unread.title') }}</strong></p>
  </div>
  <div class="heading">
    <p>{{ t('inputapproval.whole.title') }}</p>
    <p v-if="screen?.isLive" class="live" data-field="live">{{ t('inputapproval.whole.live') }}</p>
  </div>
  <p v-if="failure" class="warning" role="alert">{{ textOf(failure) }}</p>
  <template v-if="screen">
    <DrawnScreen :screen="screen" :shown="shown" @read="isScreenRead = $event" />
    <ScreenPlace :screen="screen" :has-just-moved="hasJustMoved" />
  </template>
  <p class="warning" data-field="secret">{{ t('inputapproval.whole.secret') }}</p>
</template>

<style scoped>
/* The screen gets the room: what is typed and its command stand beside each other. */
.both {
  display: grid;
  flex: none;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr));
  gap: 8px 16px;
}

.both > div {
  display: grid;
  gap: 4px;
  align-content: start;
  min-width: 0;
}

.both :deep(pre) {
  min-height: 0;
  max-height: 7em;
  padding: 5px 12px;
  border: 1px solid var(--agent);
  border-radius: 10px;
  font-size: 14px;
  font-weight: 600;
}

/* A few keys say how long they are by themselves, and each has its name on it. */
.both :deep(.size),
.plain :deep(.hidden-characters) {
  display: none;
}

.submits,
.heading {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 2px 8px;
}

.heading {
  justify-content: space-between;
}

.warning {
  flex: none;
  color: var(--danger);
}

.live {
  display: inline-flex;
  gap: 7px;
  align-items: center;
  color: var(--text-muted);
}

.live::before {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--success);
  content: "";
  animation: live 1.5s ease-in-out infinite;
}

@keyframes live {
  50% {
    opacity: 0.35;
  }
}

@media (prefers-reduced-motion: reduce) {
  .live::before {
    animation: none;
  }
}
</style>

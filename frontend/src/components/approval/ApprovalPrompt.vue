<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useApprovalAnswer } from '../../composables/approval/useApprovalAnswer'
import { useStrayInputGuard } from '../../composables/hostkey/useStrayInputGuard'
import { useFailureText } from '../../composables/useFailureText'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { ApprovalRequest } from '../../types/approval/approval'
import ApprovalText from './ApprovalText.vue'

const props = defineProps<{
  request: ApprovalRequest
  service: ApprovalService
  /** Whether the tab is on screen. */
  shown: boolean
}>()

const { t } = useI18n()
const textOf = useFailureText()
const { answering, failure, answer } = useApprovalAnswer(props.service, props.request.id)
const ready = useStrayInputGuard()

const isRead = ref(false)

const cannotApprove = computed(() => !ready.value || !isRead.value || answering.value)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const titleId = computed(() => `approval-${props.request.id}`)
</script>

<template>
  <!--
    The agent chooses when this appears, so it never takes the focus, has no
    form that Enter could submit and no shortcut: the user goes to a button.
  -->
  <section class="approval" :aria-labelledby="titleId">
    <h2 :id="titleId" role="alert">{{ t(`approval.${request.kind}.title`) }}</h2>
    <ApprovalText :parts="request.parts" :shown="shown" @read="isRead = $event" />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <div class="actions">
      <button type="button" name="deny-request" :disabled="answering" @click="answer(false)">
        {{ t('approval.deny') }}
      </button>
      <button type="button" name="approve-request" :disabled="cannotApprove" @click="answer(true)">
        {{ t('approval.approve') }}
      </button>
    </div>
  </section>
</template>

<style scoped>
/* At the end of the terminal, where the command would run. */
.approval {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 100%;
  padding: 12px;
  overflow-y: auto;
  border-top: 2px solid var(--accent);
  background: var(--surface-raised);
}

h2,
p {
  margin: 0;
}

h2 {
  font-size: 14px;
}

.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
}

.actions {
  display: flex;
  flex: none;
  gap: 10px;
}

button {
  padding: 7px 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

button[name='approve-request'] {
  border-color: var(--accent);
}

button:disabled {
  opacity: 0.6;
}
</style>

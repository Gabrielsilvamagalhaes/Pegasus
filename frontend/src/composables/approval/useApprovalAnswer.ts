import { type ComputedRef, computed, ref, shallowRef } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ApprovalId } from '../../types/approval/approval'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** The one answer the user can give to the request on screen. */
export interface ApprovalAnswer {
  answering: ComputedRef<boolean>
  /** Why the last answer to this request did not count. */
  failure: ComputedRef<CallFailure | null>
  /** The same for a request that has left the screen, until it is dismissed. */
  lateFailure: ComputedRef<CallFailure | null>
  /** `tab` is the one the user chose, for a request for one, and empty for others. */
  approveOnce(tab?: TerminalSessionId): Promise<void>
  alwaysAllow(): Promise<void>
  deny(message: string): Promise<void>
  dismissLateFailure(): void
}

/** An answer that failed, and to what. */
interface FailedAnswer {
  id: ApprovalId
  reason: CallFailure
}

/**
 * Answers the request that `current` names, once. It leaves the screen when the
 * backend says that it settled. An answer for good is told of later, once its
 * command ran, so a failure outlives its request: the user must learn that the
 * line they allowed was not added.
 *
 * @example const { answering, approveOnce } = useApprovalAnswer(service, () => request.value?.id ?? null)
 */
export function useApprovalAnswer(
  service: ApprovalService,
  current: () => ApprovalId | null,
): ApprovalAnswer {
  const answered = ref<ApprovalId | null>(null)
  const failed = shallowRef<FailedAnswer[]>([])
  const reasonFor = (isCurrent: boolean) =>
    computed(() => failed.value.find(({ id }) => (id === current()) === isCurrent)?.reason ?? null)
  async function send(call: (id: ApprovalId) => Promise<void>): Promise<void> {
    const id = current()
    if (id === null || answered.value === id) return
    answered.value = id
    failed.value = failed.value.filter((earlier) => earlier.id !== id)
    try {
      await call(id)
    } catch (error) {
      failed.value = [...failed.value, { id, reason: readCallFailure(error) }]
      if (answered.value === id) answered.value = null
    }
  }
  return {
    answering: computed(() => answered.value !== null && answered.value === current()),
    failure: reasonFor(true),
    lateFailure: reasonFor(false),
    approveOnce: (tab) =>
      send((id) => (tab ? service.approveTab(id, tab) : service.approveOnce(id))),
    alwaysAllow: () => send((id) => service.alwaysAllow(id)),
    deny: (message) => send((id) => service.deny(id, message)),
    dismissLateFailure: () => {
      const shown = failed.value.find(({ id }) => id !== current())
      failed.value = failed.value.filter((failure) => failure !== shown)
    },
  }
}

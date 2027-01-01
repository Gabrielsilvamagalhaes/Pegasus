import { onBeforeUnmount, onMounted, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ApprovalId } from '../../types/approval/approval'
import type { ScreenToApprove } from '../../types/inputapproval/screenToApprove'

/** As often as one follows with the eyes. Each look asks only the backend, not the host. */
const lookMilliseconds = 400

/** As long as useSettledOnScreen waits: a click was meant for the line that was there before. */
const settleMilliseconds = 700

/** The screen beside a request, as it goes on. */
export interface FollowedScreen {
  /** Null until it was read once. */
  screen: Readonly<ShallowRef<ScreenToApprove | null>>
  /** Whether the program moved to another place just now, so that a click may be meant for the last. */
  hasJustMoved: Readonly<Ref<boolean>>
  /** Why the last look failed. */
  failure: Readonly<ShallowRef<CallFailure | null>>
}

function useJustNow(): { isOn: Ref<boolean>; start(): void; stop(): void } {
  const isOn = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  const stop = () => clearTimeout(timer)
  const start = () => {
    stop()
    isOn.value = true
    timer = setTimeout(() => {
      isOn.value = false
    }, settleMilliseconds)
  }
  return { isOn, start, stop }
}

/**
 * Follows the screen that a request is about while it is shown. Call it from `<script setup>`.
 *
 * @example const { screen } = useScreenToApprove(service, props.request.id, () => props.shown)
 */
export function useScreenToApprove(
  service: ApprovalService,
  id: ApprovalId,
  isShown: () => boolean,
): FollowedScreen {
  const screen = shallowRef<ScreenToApprove | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  const moved = useJustNow()
  let isGone = false
  let next: ReturnType<typeof setTimeout> | undefined
  function take(now: ScreenToApprove): void {
    if (screen.value && screen.value.version !== now.version) moved.start()
    screen.value = now
    failure.value = null
  }
  async function look(): Promise<void> {
    try {
      const now = await service.readScreen(id)
      if (!isGone) take(now)
    } catch (error) {
      if (!isGone) failure.value = readCallFailure(error)
    }
  }
  async function follow(): Promise<void> {
    if (isShown() || !screen.value) await look()
    if (!isGone) next = setTimeout(follow, lookMilliseconds)
  }
  onMounted(follow)
  onBeforeUnmount(() => {
    isGone = true
    clearTimeout(next)
    moved.stop()
  })
  return { screen, hasJustMoved: moved.isOn, failure }
}

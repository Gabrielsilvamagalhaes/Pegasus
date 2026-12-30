import { onBeforeUnmount, onMounted, type Ref, ref } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { PanicService } from '../../services/panic/panicService'
import type { PanicStatus } from '../../types/panic/panic'

/** What the panic control shows and does. */
export interface Panic {
  status: Ref<PanicStatus>
  /** True after a press, until the user answered whether to send Ctrl+C. */
  offering: Ref<boolean>
  /** How many tabs got Ctrl+C, or null when none was sent. */
  interrupted: Ref<number | null>
  failure: Ref<CallFailure | null>
  press(): Promise<void>
  unblock(): Promise<void>
  interrupt(): Promise<void>
}

/**
 * The state of the panic button. A press shows the agent as blocked before the
 * backend answers, and an older answer never takes that back.
 *
 * @example const { status, press } = usePanic(service)
 */
export function usePanic(service: PanicService): Panic {
  const status = ref<PanicStatus>({ blocked: false, saved: true })
  const offering = ref(false)
  const interrupted = ref<number | null>(null)
  const failure = ref<CallFailure | null>(null)
  let latest = 0

  async function refresh(): Promise<void> {
    const asked = ++latest
    try {
      const read = await service.status()
      if (asked === latest) status.value = read
    } catch (error) {
      // A read that a press overtook has nothing to tell anymore.
      if (asked === latest) throw error
    }
  }

  async function attempt(call: () => Promise<void>): Promise<void> {
    failure.value = null
    try {
      await call()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }

  async function press(): Promise<void> {
    latest++
    status.value = { blocked: true, saved: true }
    offering.value = true
    interrupted.value = null
    await attempt(() => service.block())
    await refresh().catch(() => {
      status.value = { blocked: true, saved: failure.value === null }
    })
  }

  async function unblock(): Promise<void> {
    offering.value = false
    interrupted.value = null
    await attempt(async () => {
      await service.unblock()
      await refresh()
    })
  }

  async function interrupt(): Promise<void> {
    offering.value = false
    await attempt(async () => {
      interrupted.value = await service.interruptAgentSessions()
    })
  }

  // The system tray stops the agent too, and what then runs on is asked here.
  async function follow(): Promise<void> {
    const wasBlocked = status.value.blocked
    await refresh()
    if (status.value.blocked && !wasBlocked) offering.value = true
  }

  // One that fails leaves what is shown: whoever made the change reads again.
  onBeforeUnmount(service.onChanged(() => void follow().catch(() => {})))
  onMounted(() => attempt(refresh))

  return { status, offering, interrupted, failure, press, unblock, interrupt }
}

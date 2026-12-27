import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'

/** State of the button that connects Claude Code. */
export interface ClaudeCodeRegistrationState {
  /** Null until the backend answered. */
  registration: ShallowRef<ClaudeCodeRegistration | null>
  agentConnected: Ref<boolean>
  busy: Ref<boolean>
  /** Why the last command or read failed. */
  failure: ShallowRef<CallFailure | null>
  /** Registers, or removes the registration of the current relay. */
  toggle: () => Promise<void>
  /** Registers over the entry that runs `seen`. Call it after the user agreed. */
  replace: (seen: string) => Promise<void>
  /** Asks again, for a user who ran the command by hand. */
  refresh: () => Promise<void>
}

/**
 * Reads the registration once and watches for an agent while the scope lives.
 *
 * @example const { registration, toggle } = useClaudeCodeRegistration(service)
 */
export function useClaudeCodeRegistration(service: ClaudeCodeService): ClaudeCodeRegistrationState {
  const registration = shallowRef<ClaudeCodeRegistration | null>(null)
  const agentConnected = ref(false)
  const busy = ref(false)
  const failure = shallowRef<CallFailure | null>(null)

  async function attempt(call: () => Promise<void>): Promise<void> {
    try {
      await call()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }

  const read = () =>
    attempt(async () => {
      registration.value = await service.registration()
    })

  async function exclusively(work: () => Promise<void>): Promise<void> {
    if (busy.value) return
    busy.value = true
    failure.value = null
    await work()
    busy.value = false
  }

  const refresh = () => exclusively(read)
  const change = (command: () => Promise<void>) =>
    exclusively(async () => {
      await attempt(command)
      // Read even after a failure: the command may have done part of its work.
      await read()
    })
  const toggle = () => {
    const remove = registration.value?.state === 'registered'
    return change(() => (remove ? service.unregister() : service.register()))
  }
  const replace = (seen: string) => change(() => service.replace(seen))

  onScopeDispose(
    service.watchAgentConnection((connected) => {
      agentConnected.value = connected
    }),
  )
  void refresh()
  return { registration, agentConnected, busy, failure, toggle, replace, refresh }
}

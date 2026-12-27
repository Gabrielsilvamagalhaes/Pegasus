import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import type { ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'

/** An entry a replacement removed, or may have removed. */
export interface LostEntry {
  /** What the entry ran. */
  seen: string
  /** Adds it back from a terminal. */
  restore: string
}

/** State of the button that connects Claude Code. */
export interface ClaudeCodeRegistrationState {
  /** Null until the backend answered. */
  registration: ShallowRef<ClaudeCodeRegistration | null>
  agentConnected: Ref<boolean>
  busy: Ref<boolean>
  /** Why the last command or read failed. */
  failure: ShallowRef<CallFailure | null>
  /**
   * The entries failed replacements lost. Each outlasts `failure`, until it is
   * registered again or dismissed.
   */
  lostEntries: ShallowRef<LostEntry[]>
  /** Drops the lost entry that `restore` adds back. */
  dismiss: (restore: string) => void
  /** Registers, or removes the registration of the current relay. */
  toggle: () => Promise<void>
  /** Registers over the entry that runs `seen`. Call it after the user agreed. */
  replace: (seen: string) => Promise<void>
  /** Asks again, for a user who ran the command by hand. */
  refresh: () => Promise<void>
}

/** The entries that replacements lost, and what changes the list. */
export interface LostEntries {
  lostEntries: ShallowRef<LostEntry[]>
  /** Remembers the entry that ran `seen`. Without `restore` nothing was lost. */
  keep: (seen: string, restore: string | undefined) => void
  /** Drops the entry that `restore` adds back. */
  dismiss: (restore: string) => void
  /** Drops the entry that `found` shows registered again. */
  forgetRestored: (found: ClaudeCodeRegistration) => void
}

/**
 * Keeps each lost entry until it is registered again or dismissed.
 *
 * @example const { lostEntries, keep, dismiss, forgetRestored } = useLostEntries()
 */
function useLostEntries(): LostEntries {
  const lostEntries = shallowRef<LostEntry[]>([])
  const dismiss = (restore: string) => {
    lostEntries.value = lostEntries.value.filter((entry) => entry.restore !== restore)
  }
  const keep = (seen: string, restore: string | undefined) => {
    if (!restore) return
    dismiss(restore)
    lostEntries.value = [...lostEntries.value, { seen, restore }]
  }
  const forgetRestored = (found: ClaudeCodeRegistration) => {
    if (found.state !== 'other_command') return
    lostEntries.value = lostEntries.value.filter((entry) => entry.seen !== found.foundCommand)
  }
  return { lostEntries, keep, dismiss, forgetRestored }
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
  const { lostEntries, keep, dismiss, forgetRestored } = useLostEntries()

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
      forgetRestored(registration.value)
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
  const replace = (seen: string) =>
    change(() =>
      service.replace(seen).catch((error: unknown) => {
        keep(seen, readCallFailure(error).params.restore)
        throw error
      }),
    )

  onScopeDispose(
    service.watchAgentConnection((connected) => {
      agentConnected.value = connected
    }),
  )
  void refresh()
  return {
    registration,
    agentConnected,
    busy,
    failure,
    lostEntries,
    dismiss,
    toggle,
    replace,
    refresh,
  }
}

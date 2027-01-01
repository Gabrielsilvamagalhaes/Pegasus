import { reactive, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { SystemdService } from '../../services/systemd/systemdService'
import type { ServiceAction, SystemdOutcome, SystemdUnit } from '../../types/systemd/systemd'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** What the user asked for and did not get. `keep` is saving the password. */
export interface ServiceActionFailure {
  asked: ServiceAction | 'logs' | 'keep'
  unit: string
  failure: CallFailure
}

/** A service that ended right after the user started it. */
export interface ServiceCrash {
  action: 'start' | 'restart'
  seconds: number
}

/** What the user has to answer before something happens to a service. */
export interface ServiceQuestion {
  unit: string
  action: ServiceAction
  /** `password` when sudo wants one, and `wrong` after one that it refused. */
  about: 'action' | 'password' | 'wrong'
}

/** The password that the user typed for sudo. */
export interface TypedSudoPassword {
  password: string
  keep: boolean
}

/** What services are doing because the user asked, and how it goes. */
export interface ServiceActions {
  /** By unit. */
  working: ReadonlyMap<string, ServiceAction>
  crashes: ReadonlyMap<string, ServiceCrash>
  /** For when the user looks again: the services say how they are now. */
  forgetCrashes(): void
  question: ShallowRef<ServiceQuestion | null>
  failed: ShallowRef<ServiceActionFailure | null>
  /** Sudo said that this user may not become root. */
  isDenied: ShallowRef<boolean>
  /** Does `action`, after a question where it could hurt. */
  ask(action: ServiceAction, service: SystemdUnit): Promise<void>
  /** Does what the question is about. */
  answer(typed?: TypedSudoPassword): Promise<void>
  followLogs(service: SystemdUnit): Promise<void>
}

/** What the actions need from the panel. */
export interface ServiceActionsContext {
  sessionId(): TerminalSessionId
  /** Reads the services again. */
  refresh(): Promise<void>
  openLogs(service: SystemdUnit): Promise<void>
}

/** A restart brings most services back at once, but not the server or the way to it. */
function needsQuestion(action: ServiceAction, { risk }: SystemdUnit): boolean {
  return action === 'stop' || (action === 'restart' && risk !== '')
}

const questionKinds: Partial<Record<string, ServiceQuestion['about']>> = {
  'systemd.needs_password': 'password',
  'systemd.wrong_password': 'wrong',
}

/**
 * Runs what the user asks of services and says how it goes. It keeps no password.
 *
 * @example const { ask, working } = useServiceActions(service, { sessionId, refresh, openLogs })
 */
export function useServiceActions(
  service: SystemdService,
  { sessionId, refresh, openLogs }: ServiceActionsContext,
): ServiceActions {
  const working = reactive(new Map<string, ServiceAction>())
  const crashes = reactive(new Map<string, ServiceCrash>())
  const question = shallowRef<ServiceQuestion | null>(null)
  const failed = shallowRef<ServiceActionFailure | null>(null)
  const isDenied = shallowRef(false)

  function noteOutcome(action: ServiceAction, unit: string, outcome: SystemdOutcome): void {
    const { aftermath, keepFailure } = outcome
    if (aftermath.hasFailed && (action === 'start' || action === 'restart')) {
      crashes.set(unit, { action, seconds: aftermath.seconds })
    }
    if (!keepFailure) return
    const failure = { code: keepFailure, detail: '', params: {} }
    failed.value = { asked: 'keep', unit, failure }
  }

  function noteFailure(action: ServiceAction, unit: string, failure: CallFailure): void {
    const about = questionKinds[failure.code]
    if (about) {
      question.value = { unit, action, about }
      return
    }
    if (failure.code === 'systemd.no_sudo') isDenied.value = true
    failed.value = { asked: action, unit, failure }
  }

  async function change(
    action: ServiceAction,
    unit: string,
    { password, keep }: TypedSudoPassword,
  ): Promise<void> {
    if (working.has(unit)) return
    working.set(unit, action)
    crashes.delete(unit)
    failed.value = null
    try {
      const wanted = { action, unit, password, keepPassword: keep }
      noteOutcome(action, unit, await service.change(sessionId(), wanted))
    } catch (error) {
      noteFailure(action, unit, readCallFailure(error))
    }
    // Also after a failure: a service that did not start is another one than before.
    if (question.value?.unit !== unit) await refresh()
    working.delete(unit)
  }

  const withoutPassword: TypedSudoPassword = { password: '', keep: false }
  return {
    ...{ working, crashes, question, failed, isDenied },
    forgetCrashes: () => crashes.clear(),
    ask: async (action, item) => {
      const isRepeated = question.value?.unit === item.unit && question.value.action === action
      question.value = null
      if (isRepeated) return
      if (needsQuestion(action, item)) question.value = { unit: item.unit, action, about: 'action' }
      else await change(action, item.unit, withoutPassword)
    },
    answer: async (typed = withoutPassword) => {
      if (!question.value) return
      const { action, unit } = question.value
      question.value = null
      await change(action, unit, typed)
    },
    followLogs: async (item) => {
      failed.value = null
      try {
        await openLogs(item)
      } catch (error) {
        failed.value = { asked: 'logs', unit: item.unit, failure: readCallFailure(error) }
      }
    },
  }
}

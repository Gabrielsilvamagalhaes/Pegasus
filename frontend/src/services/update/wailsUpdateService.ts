import { type UpdateState, updatePhases } from '../../types/update/update'
import type { CallFailure } from '../callFailure'
import type { UpdateService } from './updateService'

/** As the backend sends it: the generated types are wider than `UpdateState`. */
export type SentUpdateState = Omit<UpdateState, 'phase' | 'failure'> & {
  phase: string
  failure:
    | (Omit<CallFailure, 'params'> & { params?: Record<string, string | undefined> | null })
    | null
}

/** The functions Wails generates for UpdateService in internal/app. */
export interface UpdateBindings {
  UpdateState(): PromiseLike<SentUpdateState>
  CheckForUpdate(): PromiseLike<void>
  InstallUpdate(): PromiseLike<void>
  CancelUpdateDownload(): PromiseLike<void>
  SetAutomaticUpdateChecks(automatic: boolean): PromiseLike<void>
  RestartPegasus(agreedSessions: number): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface UpdateEventSource {
  On(name: 'update:changed', listener: () => void): () => void
}

function readFailure(sent: SentUpdateState['failure']): CallFailure | null {
  if (!sent) return null
  const params = Object.entries(sent.params ?? {}).map(([name, value]) => [name, value ?? ''])
  return { code: sent.code, detail: sent.detail, params: Object.fromEntries(params) }
}

/**
 * Creates the UpdateService that talks to the Go backend.
 *
 * @example createWailsUpdateService(updateBindings, Events)
 */
export function createWailsUpdateService(
  bindings: UpdateBindings,
  events: UpdateEventSource,
): UpdateService {
  return {
    state: async () => {
      const sent = await bindings.UpdateState()
      const phase = updatePhases.find((known) => known === sent.phase) ?? 'idle'
      return { ...sent, phase, failure: readFailure(sent.failure) }
    },
    onChanged: (listener) => events.On('update:changed', () => listener()),
    check: async () => bindings.CheckForUpdate(),
    install: async () => bindings.InstallUpdate(),
    cancelDownload: async () => bindings.CancelUpdateDownload(),
    setAutomatic: async (automatic) => bindings.SetAutomaticUpdateChecks(automatic),
    restart: async (agreedSessions) => bindings.RestartPegasus(agreedSessions),
  }
}

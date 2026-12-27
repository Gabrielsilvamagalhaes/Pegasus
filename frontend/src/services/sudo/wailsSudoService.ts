import type { SudoPrompt, SudoPromptState } from '../../types/sudo/sudoPrompt'
import type { SudoService } from './sudoService'

/** A prompt as the backend sends it: session.SudoPrompt in Go. */
export interface BackendSudoPrompt {
  sessionId: string
  state: string
}

/** The functions Wails generates for SudoService in internal/app. */
export interface SudoBindings {
  HasSudoPassword(id: string): PromiseLike<boolean>
  SaveSudoPassword(id: string, password: string): PromiseLike<void>
  ForgetSudoPassword(id: string): PromiseLike<void>
  ListSudoPrompts(): PromiseLike<BackendSudoPrompt[] | null>
}

/** The part of the Wails event API this service uses. */
export interface SudoEventSource {
  On(
    name: 'sudo:prompt-changed',
    listener: (event: { data: BackendSudoPrompt }) => void,
  ): () => void
}

const states: readonly SudoPromptState[] = [
  '',
  'missing',
  'rejected',
  'unreadable',
  'spent',
  'withheld',
  'unconfirmed',
  'not_approved',
  'ticket_left',
]

/** A state this window does not know is no reason to trust the prompt. */
function toPrompt({ sessionId, state }: BackendSudoPrompt): SudoPrompt {
  return { sessionId, state: states.find((known) => known === state) ?? 'unconfirmed' }
}

/**
 * Creates the SudoService that talks to the Go backend.
 *
 * @example createWailsSudoService(sudoBindings, Events)
 */
export function createWailsSudoService(
  bindings: SudoBindings,
  events: SudoEventSource,
): SudoService {
  return {
    hasPassword: async (id) => bindings.HasSudoPassword(id),
    savePassword: async (id, password) => bindings.SaveSudoPassword(id, password),
    forgetPassword: async (id) => bindings.ForgetSudoPassword(id),
    listPrompts: async () => ((await bindings.ListSudoPrompts()) ?? []).map(toPrompt),
    onPromptChanged: (listener) =>
      events.On('sudo:prompt-changed', ({ data }) => listener(toPrompt(data))),
  }
}

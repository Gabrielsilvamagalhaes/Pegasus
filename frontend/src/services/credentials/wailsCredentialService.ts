import type {
  CredentialNotSaved,
  CredentialQuestion,
  CredentialReason,
} from '../../types/credentials/credential'
import type { TerminalSize } from '../../types/terminal/terminal'
import type { CredentialService } from './credentialService'

/** A question as the backend sends it: CredentialAsked in Go. */
export type BackendQuestion = Omit<CredentialQuestion, 'opener' | 'reason'> & {
  opener: string
  reason: string
}

/** The functions Wails generates for VaultService in internal/app. */
export interface VaultBindings {
  ListCredentialQuestions(): PromiseLike<BackendQuestion[] | null>
  AnswerCredential(reply: { questionId: string; secret: string; save: boolean }): PromiseLike<void>
  DismissCredential(id: string): PromiseLike<void>
  HasPassword(id: string): PromiseLike<boolean>
  SavePassword(id: string, password: string): PromiseLike<void>
  ForgetPassword(id: string): PromiseLike<void>
}

/** A call that Wails can stop. */
interface CancellableOpening extends PromiseLike<string> {
  cancel(): void | PromiseLike<void>
}

/** The functions of TerminalService that open a saved host. */
export interface SavedHostBindings {
  /** Wails cancels the context of the call in Go. */
  OpenSavedHost(id: string, size: TerminalSize): PromiseLike<string> & { cancel?(): unknown }
  ReopenSavedHost(id: string, size: TerminalSize, ended: string): PromiseLike<string>
  OpenLastTab(
    id: string,
    size: TerminalSize,
    last: { tabId: string; directory: string; private: boolean },
  ): CancellableOpening
}

/** Payloads of the events internal/app emits, by event name. */
export interface CredentialEventPayloads {
  'credentials:asked': BackendQuestion
  'credentials:settled': { questionId: string }
  'credentials:not-saved': {
    hostId: string
    label: string
    kind: string
    code: string
    detail: string
    params: { [name: string]: string | undefined } | null
  }
}

/** The part of the Wails event API this service uses. */
export interface CredentialEventSource {
  On<Name extends keyof CredentialEventPayloads>(
    name: Name,
    listener: (event: { data: CredentialEventPayloads[Name] }) => void,
  ): () => void
}

const reasons: readonly CredentialReason[] = ['missing', 'rejected', 'unreadable']

function toQuestion(sent: BackendQuestion): CredentialQuestion {
  return {
    ...sent,
    opener: sent.opener === 'agent' ? 'agent' : 'user',
    reason: reasons.find((known) => known === sent.reason) ?? 'missing',
  }
}

function toNotSaved(sent: CredentialEventPayloads['credentials:not-saved']): CredentialNotSaved {
  const { hostId, label, kind, code, detail } = sent
  const params = Object.fromEntries(
    Object.entries(sent.params ?? {}).map(([name, value]) => [name, value ?? '']),
  )
  return { hostId, label, kind, failure: { code, detail, params } }
}

type Subscriptions = Pick<CredentialService, 'onAsked' | 'onSettled' | 'onNotSaved'>

function subscriptionsOf(events: CredentialEventSource): Subscriptions {
  return {
    onAsked: (listener) => events.On('credentials:asked', ({ data }) => listener(toQuestion(data))),
    onSettled: (listener) =>
      events.On('credentials:settled', ({ data }) => listener(data.questionId)),
    onNotSaved: (listener) =>
      events.On('credentials:not-saved', ({ data }) => listener(toNotSaved(data))),
  }
}

/** Cancels the call when `signal` says so. Its failure is then the one of a dismissed question. */
async function untilAborted(
  opening: ReturnType<SavedHostBindings['OpenSavedHost']>,
  signal?: AbortSignal,
): Promise<string> {
  signal?.addEventListener('abort', () => void opening.cancel?.(), { once: true })
  try {
    return await opening
  } catch (error) {
    if (!signal?.aborted) throw error
    const detail = 'the user cancelled the connection'
    throw new Error(detail, { cause: { code: 'credentials.cancelled', detail } })
  }
}

/**
 * Creates the CredentialService that talks to the Go backend.
 *
 * @example createWailsCredentialService(vaultBindings, terminalBindings, Events)
 */
export function createWailsCredentialService(
  vault: VaultBindings,
  savedHosts: SavedHostBindings,
  events: CredentialEventSource,
): CredentialService {
  return {
    ...subscriptionsOf(events),
    openHost: async (id, size, signal) => untilAborted(savedHosts.OpenSavedHost(id, size), signal),
    reopenHost: async (id, size, ended) => savedHosts.ReopenSavedHost(id, size, ended),
    openLastTab: async (id, size, { tabId, directory, isPrivate }, signal) => {
      const call = savedHosts.OpenLastTab(id, size, { tabId, directory, private: isPrivate })
      signal.addEventListener('abort', () => void call.cancel(), { once: true })
      return call
    },
    listQuestions: async () => ((await vault.ListCredentialQuestions()) ?? []).map(toQuestion),
    answer: async (questionId, secret, save) =>
      vault.AnswerCredential({ questionId, secret, save }),
    dismiss: async (id) => vault.DismissCredential(id),
    hasPassword: async (id) => vault.HasPassword(id),
    savePassword: async (id, password) => vault.SavePassword(id, password),
    forgetPassword: async (id) => vault.ForgetPassword(id),
  }
}

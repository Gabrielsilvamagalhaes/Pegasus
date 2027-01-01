import type {
  CredentialNotSaved,
  CredentialQuestion,
  CredentialQuestionId,
} from '../../../types/credentials/credential'
import type { HostId } from '../../../types/hosts/host'
import type { LastTabState } from '../../../types/lasttabs/lastTab'
import type { TabId } from '../../../types/tabs/tab'
import type { TerminalSessionId, TerminalSize } from '../../../types/terminal/terminal'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { CredentialService } from '../credentialService'

/** Builds a rejection as the backend codes it. */
export function codedError(code: string, detail = code): Error {
  return new Error(detail, { cause: { code, detail } })
}

/** A connection being opened, for the test to settle. */
interface PendingOpening {
  hostId: HostId
  resolve(id: TerminalSessionId): void
  reject(error: Error): void
}

/** A question about the host `a` of the fixtures. */
export function questionFixture(changes: Partial<CredentialQuestion> = {}): CredentialQuestion {
  return {
    questionId: 'q1',
    hostId: 'a',
    label: 'db-1',
    address: '10.0.0.1',
    port: 22,
    user: 'root',
    kind: 'password',
    opener: 'user',
    attempt: 1,
    reason: 'missing',
    saved: false,
    ...changes,
  }
}

/**
 * Plays the backend: connections stay pending until `succeed` or `fail`, and
 * `ask`, `settle` and `refuseSaving` send its events. Dismissing a question
 * fails the connection of its host, as the backend does.
 */
export class FakeCredentialService implements CredentialService {
  readonly opened: HostId[] = []
  /** The ended sessions whose tab was connected again. */
  readonly reopened: TerminalSessionId[] = []
  /** The tabs of the last time that were connected, with what they had. */
  readonly lastTabs: (LastTabState & { tabId: TabId })[] = []
  readonly answers: { id: CredentialQuestionId; secret: string; save: boolean }[] = []
  readonly dismissed: CredentialQuestionId[] = []
  readonly passwords = new Map<HostId, string>()
  /** What `listQuestions` returns. */
  waiting: CredentialQuestion[] = []
  /** When set, every call but `openHost` rejects with it. */
  error: Error | null = null
  private openings: PendingOpening[] = []
  private asked = new Map<CredentialQuestionId, HostId>()
  private sessions = 0
  private askedListeners = new Set<(question: CredentialQuestion) => void>()
  private settledListeners = new Set<(id: CredentialQuestionId) => void>()
  private notSavedListeners = new Set<(notSaved: CredentialNotSaved) => void>()

  openHost(id: HostId, _size?: TerminalSize, signal?: AbortSignal): Promise<TerminalSessionId> {
    this.opened.push(id)
    signal?.addEventListener('abort', () => this.fail(id, 'credentials.cancelled'))
    return new Promise((resolve, reject) => {
      this.openings.push({ hostId: id, resolve, reject })
    })
  }

  reopenHost(
    id: HostId,
    _size: TerminalSize,
    ended: TerminalSessionId,
  ): Promise<TerminalSessionId> {
    this.reopened.push(ended)
    return this.openHost(id)
  }

  openLastTab(
    id: HostId,
    _size: TerminalSize,
    last: LastTabState & { tabId: TabId },
    signal: AbortSignal,
  ): Promise<TerminalSessionId> {
    this.lastTabs.push(last)
    signal.addEventListener('abort', () => this.fail(id, 'terminal.unknown'), { once: true })
    return this.openHost(id)
  }

  succeed(hostId: HostId): void {
    this.sessions++
    const sessionId = this.sessions === 1 ? 'fake-session' : `fake-session-${this.sessions}`
    this.takeOpening(hostId)?.resolve(sessionId)
  }

  fail(hostId: HostId, code: string): void {
    this.takeOpening(hostId)?.reject(codedError(code))
  }

  ask(changes: Partial<CredentialQuestion> = {}): void {
    const question = questionFixture(changes)
    this.asked.set(question.questionId, question.hostId)
    for (const listener of this.askedListeners) listener(question)
  }

  settle(id: CredentialQuestionId): void {
    for (const listener of this.settledListeners) listener(id)
  }

  refuseSaving(notSaved: CredentialNotSaved): void {
    for (const listener of this.notSavedListeners) listener(notSaved)
  }

  async listQuestions(): Promise<CredentialQuestion[]> {
    this.failIfTold()
    return this.waiting
  }

  onAsked(listener: (question: CredentialQuestion) => void): Unsubscribe {
    this.askedListeners.add(listener)
    return () => this.askedListeners.delete(listener)
  }

  onSettled(listener: (id: CredentialQuestionId) => void): Unsubscribe {
    this.settledListeners.add(listener)
    return () => this.settledListeners.delete(listener)
  }

  onNotSaved(listener: (notSaved: CredentialNotSaved) => void): Unsubscribe {
    this.notSavedListeners.add(listener)
    return () => this.notSavedListeners.delete(listener)
  }

  async answer(id: CredentialQuestionId, secret: string, save: boolean): Promise<void> {
    this.failIfTold()
    this.answers.push({ id, secret, save })
    this.settle(id)
  }

  async dismiss(id: CredentialQuestionId): Promise<void> {
    this.failIfTold()
    this.dismissed.push(id)
    this.settle(id)
    this.fail(this.asked.get(id) ?? '', 'credentials.cancelled')
  }

  async hasPassword(id: HostId): Promise<boolean> {
    this.failIfTold()
    return this.passwords.has(id)
  }

  async savePassword(id: HostId, password: string): Promise<void> {
    this.failIfTold()
    this.passwords.set(id, password)
  }

  async forgetPassword(id: HostId): Promise<void> {
    this.failIfTold()
    this.passwords.delete(id)
  }

  private takeOpening(hostId: HostId): PendingOpening | undefined {
    const index = this.openings.findIndex((opening) => opening.hostId === hostId)
    return index < 0 ? undefined : this.openings.splice(index, 1)[0]
  }

  private failIfTold(): void {
    if (this.error) throw this.error
  }
}

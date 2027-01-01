import type { InjectionKey } from 'vue'
import type {
  CredentialNotSaved,
  CredentialQuestion,
  CredentialQuestionId,
} from '../../types/credentials/credential'
import type { HostId } from '../../types/hosts/host'
import type { LastTabState } from '../../types/lasttabs/lastTab'
import type { TabId } from '../../types/tabs/tab'
import type { TerminalSessionId, TerminalSize } from '../../types/terminal/terminal'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * Saved credentials and the connections that use them. Secrets only go in: no
 * call returns one. Every call rejects with an error `readCallFailure` understands.
 */
export interface CredentialService {
  /**
   * Connects to a saved host. It asks through `onAsked` when no saved password
   * works, so it may stay pending while the user types. Aborting `signal` gives up on it,
   * and it rejects as if its question had been dismissed.
   */
  openHost(id: HostId, size: TerminalSize, signal?: AbortSignal): Promise<TerminalSessionId>
  /**
   * `openHost` for the tab of a session that ended. A tab that the user keeps from the
   * agent stays so, from the first moment of the new session.
   */
  reopenHost(id: HostId, size: TerminalSize, ended: TerminalSessionId): Promise<TerminalSessionId>
  /**
   * `openHost` for a tab of the last time. What it asks carries the tab. It gives up once
   * `signal` aborts.
   */
  openLastTab(
    id: HostId,
    size: TerminalSize,
    last: LastTabState & { tabId: TabId },
    signal: AbortSignal,
  ): Promise<TerminalSessionId>
  /** The questions already waiting, oldest first. */
  listQuestions(): Promise<CredentialQuestion[]>
  onAsked(listener: (question: CredentialQuestion) => void): Unsubscribe
  /** Told when a question was answered, dismissed or dropped. */
  onSettled(listener: (id: CredentialQuestionId) => void): Unsubscribe
  onNotSaved(listener: (notSaved: CredentialNotSaved) => void): Unsubscribe
  /** `save` keeps the secret in the keyring once the server accepts it. */
  answer(id: CredentialQuestionId, secret: string, save: boolean): Promise<void>
  /** Gives up on the connection that asked. */
  dismiss(id: CredentialQuestionId): Promise<void>
  hasPassword(id: HostId): Promise<boolean>
  savePassword(id: HostId, password: string): Promise<void>
  forgetPassword(id: HostId): Promise<void>
}

/**
 * Injects the credential service.
 *
 * @example const service = injectRequired(credentialServiceKey)
 */
export const credentialServiceKey: InjectionKey<CredentialService> = Symbol('CredentialService')

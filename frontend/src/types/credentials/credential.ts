import type { CallFailure } from '../../services/callFailure'
import type { HostId } from '../hosts/host'
import type { TabId } from '../tabs/tab'
import type { SessionOpener, TerminalTarget } from '../terminal/terminal'

/** Identifies one question to the user. The backend creates it. */
export type CredentialQuestionId = string

/** Why a credential is asked for. Each value has a message under `credentials.reason`. */
export type CredentialReason = 'missing' | 'rejected' | 'unreadable'

/** A connection waiting for the user to type a credential. It holds no secret. */
export interface CredentialQuestion extends TerminalTarget {
  questionId: CredentialQuestionId
  /** The tab of the last time that waits for the answer, and shows the question itself. */
  tabId?: TabId
  hostId: HostId
  /** The name of the host. */
  label: string
  /**
   * What is asked for: `password`, for one. Its texts are under
   * `credentials.kind.<kind>`, so a new kind adds those and nothing else.
   */
  kind: string
  opener: SessionOpener
  /** Counts the connection attempts from 1. */
  attempt: number
  reason: CredentialReason
  /** Whether saving the answer replaces a saved credential. */
  saved: boolean
}

/** A question on screen. */
export interface OpenCredentialQuestion extends CredentialQuestion {
  /** The user walked away from its host, so it only waits for the backend to drop it. */
  left: boolean
  /** The other host whose question it replaced on screen, or null. */
  previous: string | null
}

/** Why the credential of an open session did not reach the keyring. */
export interface CredentialNotSaved {
  hostId: HostId
  label: string
  /** As in `CredentialQuestion`. */
  kind: string
  failure: CallFailure
}

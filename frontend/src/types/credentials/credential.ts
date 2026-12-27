import type { CallFailure } from '../../services/callFailure'
import type { HostId } from '../hosts/host'
import type { SessionOpener, TerminalTarget } from '../terminal/terminal'

/** Identifies one question to the user. The backend creates it. */
export type CredentialQuestionId = string

/** Why a credential is asked for. Each value has a message under `credentials.reason`. */
export type CredentialReason = 'missing' | 'rejected' | 'unreadable'

/** A connection waiting for the user to type a credential. It holds no secret. */
export interface CredentialQuestion extends TerminalTarget {
  questionId: CredentialQuestionId
  hostId: HostId
  /** The name of the host. */
  label: string
  /** What is asked for: `password`, for one. */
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
  /** False when the user was typing elsewhere as it came: those keys are not for it. */
  takesFocus: boolean
}

/** Why the password of an open session did not reach the keyring. */
export interface CredentialNotSaved {
  hostId: HostId
  label: string
  failure: CallFailure
}

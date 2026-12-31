import type { ApprovalId, ApprovalRequest, ApprovalTimeout } from '../../../types/approval/approval'
import type { FileComparison } from '../../../types/linediff/lineDiff'
import type { FolderToCopy } from '../../../types/transfer/folder'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ApprovalService } from '../approvalService'

/** A request for the command `text`, overridable field by field. */
export function approvalRequest(
  text: string,
  over: Partial<ApprovalRequest> = {},
): ApprovalRequest {
  const parts = [{ text, escaped: false }]
  const id = `request-${text}`
  const flags = { returnsTerminal: false, isApproved: false, mayVary: false, hasChanges: false }
  const plain = { reason: '', noAlways: null, ...flags } as const
  return { id, kind: 'command', sessionId: 'agents', parts, ...plain, ...over }
}

/** An answer as the user gave it, for one request. */
export interface FakeAnswer {
  id: ApprovalId
  choice: 'once' | 'always' | 'deny'
  message?: string
}

/**
 * Lets a test play the agent with `ask` and `drop`. An answered request settles
 * by itself. Set `error` to make every answer and setting reject with it, and
 * `answering` to hold answers back until it resolves.
 */
export class FakeApprovalService implements ApprovalService {
  error: Error | null = null
  answering: Promise<void> = Promise.resolve()
  timeout: ApprovalTimeout = { minutes: 5, min: 1, max: 60 }
  hasNotices = true
  /** What every request does to a file, or null to fail with `error`. */
  changes: FileComparison | null = null
  /** What every request does to a folder, or null to fail with `error`. */
  folder: FolderToCopy | null = null
  readonly answers: FakeAnswer[] = []
  private readonly askedListeners = new Set<(request: ApprovalRequest) => void>()
  private readonly settledListeners = new Set<(id: ApprovalId) => void>()

  constructor(public waiting: ApprovalRequest[] = []) {}

  /** How many listeners are subscribed. */
  get listening(): number {
    return this.askedListeners.size + this.settledListeners.size
  }

  async listRequests(): Promise<ApprovalRequest[]> {
    return this.waiting
  }

  async readChanges(): Promise<FileComparison> {
    if (!this.changes) throw this.error ?? new Error('no changes')
    return this.changes
  }

  async readFolder(): Promise<FolderToCopy> {
    if (!this.folder) throw this.error ?? new Error('no folder')
    return this.folder
  }

  async readFolderFile(): Promise<FileComparison> {
    return this.readChanges()
  }

  onAsked(listener: (request: ApprovalRequest) => void): Unsubscribe {
    this.askedListeners.add(listener)
    return () => this.askedListeners.delete(listener)
  }

  onSettled(listener: (id: ApprovalId) => void): Unsubscribe {
    this.settledListeners.add(listener)
    return () => this.settledListeners.delete(listener)
  }

  approveOnce(id: ApprovalId): Promise<void> {
    return this.take({ id, choice: 'once' })
  }

  alwaysAllow(id: ApprovalId): Promise<void> {
    return this.take({ id, choice: 'always' })
  }

  deny(id: ApprovalId, message: string): Promise<void> {
    return this.take({ id, choice: 'deny', message })
  }

  async readTimeout(): Promise<ApprovalTimeout> {
    return this.timeout
  }

  async saveTimeout(minutes: number): Promise<void> {
    if (this.error) throw this.error
    this.timeout = { ...this.timeout, minutes }
  }

  async readNotices(): Promise<boolean> {
    return this.hasNotices
  }

  async saveNotices(isEnabled: boolean): Promise<void> {
    if (this.error) throw this.error
    this.hasNotices = isEnabled
  }

  ask(request: ApprovalRequest): void {
    this.waiting = [...this.waiting, request]
    for (const listener of [...this.askedListeners]) listener(request)
  }

  /** The backend tells that a request is approved and waits for its terminal. */
  approveEarly(id: ApprovalId): void {
    this.waiting = this.waiting.map((asked) =>
      asked.id === id ? { ...asked, isApproved: true } : asked,
    )
    const approved = this.waiting.find((asked) => asked.id === id)
    if (approved) for (const listener of [...this.askedListeners]) listener(approved)
  }

  private async take(answer: FakeAnswer): Promise<void> {
    await this.answering
    if (this.error) throw this.error
    this.answers.push(answer)
    this.drop(answer.id)
  }

  drop(id: ApprovalId): void {
    this.waiting = this.waiting.filter((request) => request.id !== id)
    for (const listener of [...this.settledListeners]) listener(id)
  }
}

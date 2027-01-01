import type { ApprovalId, ApprovalRequest, ApprovalTimeout } from '../../../types/approval/approval'
import type { ScreenToApprove } from '../../../types/inputapproval/screenToApprove'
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
  const flags = { returnsTerminal: false, isApproved: false, mayVary: false }
  const shown = { hasChanges: false, hasScreen: false, database: null, client: '' }
  const plain = { reason: '', noAlways: null, ...flags, ...shown } as const
  return { id, kind: 'command', sessionId: 'agents', parts, ...plain, ...over }
}

/** An answer as the user gave it, for one request. */
export interface FakeAnswer {
  id: ApprovalId
  choice: 'once' | 'always' | 'deny'
  message?: string
  /** Of the screen that was approved. */
  version?: number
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
  /** The screen beside every request, or null to fail with `error`. */
  screen: ScreenToApprove | null = null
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

  async readScreen(): Promise<ScreenToApprove> {
    if (!this.screen) throw this.error ?? new Error('no screen')
    return this.screen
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

  approveScreen(id: ApprovalId, version: number): Promise<void> {
    return this.take({ id, choice: 'once', version })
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

/** A request for a query of `storefront`, overridable field by field. */
export function queryRequest(text: string, over: Partial<ApprovalRequest> = {}): ApprovalRequest {
  const database = { connectionId: 'd1', name: 'storefront', place: 'db-primary', user: 'app' }
  return approvalRequest(text, {
    kind: 'database',
    database: { ...database, database: 'shop' },
    client: 'agent-1-a',
    noAlways: { code: 'approval.asked_every_time', detail: '', params: {} },
    ...over,
  })
}

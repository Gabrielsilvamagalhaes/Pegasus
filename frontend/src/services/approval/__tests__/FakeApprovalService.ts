import type { ApprovalId, ApprovalRequest, ApprovalTimeout } from '../../../types/approval/approval'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ApprovalService } from '../approvalService'

/** A request for the command `text`, overridable field by field. */
export function approvalRequest(
  text: string,
  over: Partial<ApprovalRequest> = {},
): ApprovalRequest {
  const parts = [{ text, escaped: false }]
  const id = `request-${text}`
  return { id, kind: 'command', sessionId: 'agents', parts, reason: '', noAlways: null, ...over }
}

/** An answer as the user gave it, for one request. */
export interface FakeAnswer {
  id: ApprovalId
  choice: 'once' | 'always' | 'deny'
  message?: string
  /** The tab the user approved, for a request for one. */
  tab?: TerminalSessionId
}

/**
 * Lets a test play the agent with `ask` and `drop`. An answered request settles
 * by itself. Set `error` to make every answer and the timeout reject with it, and
 * `answering` to hold answers back until it resolves.
 */
export class FakeApprovalService implements ApprovalService {
  error: Error | null = null
  answering: Promise<void> = Promise.resolve()
  timeout: ApprovalTimeout = { minutes: 5, min: 1, max: 60 }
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

  approveTab(id: ApprovalId, tab: TerminalSessionId): Promise<void> {
    return this.take({ id, choice: 'once', tab })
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

  ask(request: ApprovalRequest): void {
    this.waiting = [...this.waiting, request]
    for (const listener of [...this.askedListeners]) listener(request)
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

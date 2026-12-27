import type { ApprovalId, ApprovalRequest } from '../../../types/approval/approval'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ApprovalService } from '../approvalService'

/** A request for the command `text`, overridable field by field. */
export function approvalRequest(
  text: string,
  over: Partial<ApprovalRequest> = {},
): ApprovalRequest {
  const parts = [{ text, escaped: false }]
  return { id: `request-${text}`, kind: 'command', sessionId: 'agents', parts, ...over }
}

/**
 * Lets a test play the agent with `ask` and `drop`. An answered request settles
 * by itself. Set `error` to make every answer reject with it.
 */
export class FakeApprovalService implements ApprovalService {
  error: Error | null = null
  readonly answers: { id: ApprovalId; isApproved: boolean }[] = []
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

  async answer(id: ApprovalId, isApproved: boolean): Promise<void> {
    if (this.error) throw this.error
    this.answers.push({ id, isApproved })
    this.drop(id)
  }

  ask(request: ApprovalRequest): void {
    this.waiting = [...this.waiting, request]
    for (const listener of [...this.askedListeners]) listener(request)
  }

  drop(id: ApprovalId): void {
    this.waiting = this.waiting.filter((request) => request.id !== id)
    for (const listener of [...this.settledListeners]) listener(id)
  }
}

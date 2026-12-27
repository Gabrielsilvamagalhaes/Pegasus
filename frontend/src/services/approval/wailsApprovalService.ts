import type { ApprovalPart, ApprovalRequest } from '../../types/approval/approval'
import type { ApprovalService } from './approvalService'

/** A request as the backend sends it: ApprovalAsked in Go. */
export type BackendApproval = Omit<ApprovalRequest, 'parts'> & { parts: ApprovalPart[] | null }

/** The functions Wails generates for ApprovalService in internal/app. */
export interface ApprovalBindings {
  ListApprovals(): PromiseLike<BackendApproval[] | null>
  AnswerApproval(id: string, isApproved: boolean): PromiseLike<void>
}

/** Payloads of the events internal/app emits, by event name. */
export interface ApprovalEventPayloads {
  'approval:asked': BackendApproval
  'approval:settled': { id: string }
}

/** The part of the Wails event API this service uses. */
export interface ApprovalEventSource {
  On<Name extends keyof ApprovalEventPayloads>(
    name: Name,
    listener: (event: { data: ApprovalEventPayloads[Name] }) => void,
  ): () => void
}

function toRequest(sent: BackendApproval): ApprovalRequest {
  return { ...sent, parts: sent.parts ?? [] }
}

/**
 * Creates the ApprovalService that talks to the Go backend.
 *
 * @example createWailsApprovalService(approvalBindings, Events)
 */
export function createWailsApprovalService(
  bindings: ApprovalBindings,
  events: ApprovalEventSource,
): ApprovalService {
  return {
    listRequests: async () => ((await bindings.ListApprovals()) ?? []).map(toRequest),
    onAsked: (listener) => events.On('approval:asked', ({ data }) => listener(toRequest(data))),
    onSettled: (listener) => events.On('approval:settled', ({ data }) => listener(data.id)),
    answer: async (id, isApproved) => bindings.AnswerApproval(id, isApproved),
  }
}

import type {
  ApprovalPart,
  ApprovalReason,
  ApprovalRequest,
  ApprovalTimeout,
} from '../../types/approval/approval'
import type { ScreenSpan, ScreenToApprove } from '../../types/inputapproval/screenToApprove'
import type { CallFailure } from '../callFailure'
import { readComparison, type SentComparison } from '../linediff/readComparison'
import type { ApprovalService } from './approvalService'
import { readFolderToCopy, type SentFolder } from './readFolderToCopy'

/** A request as the backend sends it: ApprovalAsked in Go. */
export type BackendApproval = Omit<ApprovalRequest, 'parts' | 'reason' | 'noAlways'> & {
  parts: ApprovalPart[] | null
  reason: string
  noAlways: BackendRefusal | null
}

/** CodedError in Go, which leaves out params it does not have. */
type BackendRefusal = Pick<CallFailure, 'code' | 'detail'> & {
  params?: Record<string, string | undefined> | null
}

/** ScreenToApprove in Go, where an empty list is null. */
export type SentScreen = Omit<ScreenToApprove, 'rows' | 'marked'> & {
  rows: (ScreenSpan[] | null)[] | null
  marked: string[] | null
}

/** The functions Wails generates for ApprovalService in internal/app. */
export interface ApprovalBindings {
  ListApprovals(): PromiseLike<BackendApproval[] | null>
  ApprovalChanges(id: string): PromiseLike<SentComparison>
  ApprovalFolder(id: string): PromiseLike<SentFolder>
  ApprovalFolderFile(id: string, place: number): PromiseLike<SentComparison>
  ApprovalScreen(id: string): PromiseLike<SentScreen>
  ApproveOnce(id: string): PromiseLike<void>
  ApproveScreen(id: string, version: number): PromiseLike<void>
  AlwaysAllow(id: string): PromiseLike<void>
  DenyRequest(id: string, message: string): PromiseLike<void>
  ApprovalTimeout(): PromiseLike<ApprovalTimeout>
  SetApprovalTimeout(minutes: number): PromiseLike<void>
  ApprovalNotices(): PromiseLike<boolean>
  SetApprovalNotices(isEnabled: boolean): PromiseLike<void>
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

function toFailure({ code, detail, params }: BackendRefusal): CallFailure {
  const given = Object.entries(params ?? {}).map(([name, value]) => [name, value ?? ''])
  return { code, detail, params: Object.fromEntries(given) }
}

const reasons: readonly ApprovalReason[] = [
  'hidden_command',
  'sudo_ticket_left',
  'sudo_not_alone',
  'sudo_not_alone_ticket_left',
  'input_sudo_unlocked',
  'input_line_edited',
  'input_hidden_command',
]

function toRequest(sent: BackendApproval): ApprovalRequest {
  const noAlways = sent.noAlways && toFailure(sent.noAlways)
  const reason = reasons.find((known) => known === sent.reason) ?? ''
  return { ...sent, parts: sent.parts ?? [], reason, noAlways }
}

function toScreen(sent: SentScreen): ScreenToApprove {
  return { ...sent, rows: (sent.rows ?? []).map((row) => row ?? []), marked: sent.marked ?? [] }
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
    readChanges: async (id) => readComparison(await bindings.ApprovalChanges(id)),
    readFolder: async (id) => readFolderToCopy(await bindings.ApprovalFolder(id)),
    readFolderFile: async (id, place) =>
      readComparison(await bindings.ApprovalFolderFile(id, place)),
    readScreen: async (id) => toScreen(await bindings.ApprovalScreen(id)),
    onAsked: (listener) => events.On('approval:asked', ({ data }) => listener(toRequest(data))),
    onSettled: (listener) => events.On('approval:settled', ({ data }) => listener(data.id)),
    approveOnce: async (id) => bindings.ApproveOnce(id),
    approveScreen: async (id, version) => bindings.ApproveScreen(id, version),
    alwaysAllow: async (id) => bindings.AlwaysAllow(id),
    deny: async (id, message) => bindings.DenyRequest(id, message),
    readTimeout: async () => bindings.ApprovalTimeout(),
    saveTimeout: async (minutes) => bindings.SetApprovalTimeout(minutes),
    readNotices: async () => bindings.ApprovalNotices(),
    saveNotices: async (isEnabled) => bindings.SetApprovalNotices(isEnabled),
  }
}

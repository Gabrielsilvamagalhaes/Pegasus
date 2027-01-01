import {
  type ChatChange,
  type ChatFailure,
  type ChatId,
  type ChatItem,
  type ChatMessage,
  type ChatSnapshot,
  type ChatSummary,
  type ChatWaitingId,
  type ChatWaitingMessage,
  type ClaudeSignIn,
  chatFailureKinds,
  chatItemKinds,
  chatItemStates,
  chatTurns,
} from '../../types/chat/chat'
import type { ChatModel } from '../../types/chat/chatEngine'
import type { ChatSkill } from '../../types/chat/chatSkill'
import type { ChatService } from './chatService'
import { readAttachment, type SentAttachment } from './wailsAttachmentService'

/** As the backend sends them: the generated types are wider than ours. */
export type SentChatItem = Omit<
  ChatItem,
  'kind' | 'state' | 'exitCode' | 'rowCount' | 'attachments'
> & {
  kind: string
  state: string
  exitCode?: number | null
  rowCount?: number | null
  attachments: SentAttachment[] | null
}
export type SentChatWaiting = Omit<ChatWaitingMessage, 'attachments'> & {
  attachments: SentAttachment[] | null
}
/** Why an answer ended early, as the backend sends it. */
export type SentChatFailure = { kind: string; detail: string }
export type SentChatSnapshot = Omit<ChatSnapshot, 'turn' | 'failure' | 'items' | 'waiting'> & {
  turn: string
  failure: SentChatFailure | null
  items: SentChatItem[] | null
  waiting: SentChatWaiting[] | null
}
/** A list that is empty can come as null. */
export type SentChatModel = Omit<ChatModel, 'efforts'> & { efforts: string[] | null }
export type SentChatChange = SentChatSnapshot & Pick<ChatChange, 'growth'>

/** The functions Wails generates for ChatService in internal/app. */
export interface ChatBindings {
  CurrentChat(): PromiseLike<SentChatSnapshot>
  ChatSignIn(): PromiseLike<string>
  ChatModels(): PromiseLike<SentChatModel[] | null>
  ChatSkills(): PromiseLike<ChatSkill[] | null>
  SendChatMessage(message: ChatMessage): PromiseLike<void>
  TakeBackChatMessage(id: ChatWaitingId): PromiseLike<void>
  SendChatMessageNow(id: ChatWaitingId): PromiseLike<void>
  StopChatAnswer(): PromiseLike<void>
  StartNewChat(): PromiseLike<SentChatSnapshot>
  EarlierChats(): PromiseLike<ChatSummary[] | null>
  OpenEarlierChat(id: ChatId): PromiseLike<SentChatSnapshot>
  OpenEarlierChatInstead(id: ChatId): PromiseLike<SentChatSnapshot>
  DeleteChat(id: ChatId): PromiseLike<SentChatSnapshot>
}

/** The part of the Wails event API this service uses. */
export interface ChatEventSource {
  On(name: 'chat:changed', listener: (event: { data: SentChatChange }) => void): () => void
}

/** A value this version does not know becomes the one that promises the least. */
function known<Value extends string>(values: readonly Value[], sent: string, other: Value): Value {
  return values.find((value) => value === sent) ?? other
}

function readItem(sent: SentChatItem): ChatItem {
  return {
    ...sent,
    kind: known(chatItemKinds, sent.kind, 'tool'),
    state: known(chatItemStates, sent.state, 'unfinished'),
    exitCode: sent.exitCode ?? null,
    rowCount: sent.rowCount ?? null,
    attachments: (sent.attachments ?? []).map(readAttachment),
  }
}

function readWaiting(sent: SentChatWaiting): ChatWaitingMessage {
  return { ...sent, attachments: (sent.attachments ?? []).map(readAttachment) }
}

/**
 * Reads why an answer ended early, or null when it did not.
 *
 * @example readChatFailure({ kind: 'offline', detail: '' })
 */
export function readChatFailure(sent: SentChatFailure | null): ChatFailure | null {
  return sent && { kind: known(chatFailureKinds, sent.kind, 'other'), detail: sent.detail }
}

/**
 * Reads a chat as the backend sends it.
 *
 * @example readChatSnapshot(await bindings.CurrentChat())
 */
export function readChatSnapshot<Sent extends SentChatSnapshot>(sent: Sent) {
  return {
    ...sent,
    turn: known(chatTurns, sent.turn, 'idle'),
    failure: readChatFailure(sent.failure),
    items: (sent.items ?? []).map(readItem),
    waiting: (sent.waiting ?? []).map(readWaiting),
  }
}

function readSignIn(sent: string): ClaudeSignIn {
  return known(['signed_in', 'signed_out', 'unknown'], sent, 'unknown')
}

/**
 * Creates the ChatService that talks to the Go backend.
 *
 * @example createWailsChatService(chatBindings, Events)
 */
export function createWailsChatService(
  bindings: ChatBindings,
  events: ChatEventSource,
): ChatService {
  return {
    current: async () => readChatSnapshot(await bindings.CurrentChat()),
    onChanged: (listener) =>
      events.On('chat:changed', ({ data }) => listener(readChatSnapshot(data))),
    signIn: async () => readSignIn(await bindings.ChatSignIn()),
    models: async () =>
      ((await bindings.ChatModels()) ?? []).map((sent) => ({
        ...sent,
        efforts: sent.efforts ?? [],
      })),
    skills: async () => (await bindings.ChatSkills()) ?? [],
    send: async (message) => bindings.SendChatMessage(message),
    takeBack: async (id) => bindings.TakeBackChatMessage(id),
    sendNow: async (id) => bindings.SendChatMessageNow(id),
    stop: async () => bindings.StopChatAnswer(),
    startNew: async () => readChatSnapshot(await bindings.StartNewChat()),
    earlier: async () => (await bindings.EarlierChats()) ?? [],
    open: async (id) => readChatSnapshot(await bindings.OpenEarlierChat(id)),
    openInstead: async (id) => readChatSnapshot(await bindings.OpenEarlierChatInstead(id)),
    remove: async (id) => readChatSnapshot(await bindings.DeleteChat(id)),
  }
}

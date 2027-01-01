import type { ChatAgentNumber } from '../chatagents/chatAgent'
import type { ConnectionId } from '../database/connection'
import type { HostId } from '../hosts/host'
import type { TerminalSessionId } from '../terminal/terminal'
import type { AttachmentId, ChatAttachment } from './attachment'
import type { ChatEngine } from './chatEngine'

/** Identifies a chat. The backend creates it. */
export type ChatId = string

/** What a line of a chat is. ItemKind in internal/chat. */
export const chatItemKinds = [
  'user',
  'agent',
  'command',
  'query',
  'tool',
  'to_agent',
  'from_agent',
  'rules',
  'opened_agent',
] as const
export type ChatItemKind = (typeof chatItemKinds)[number]

/** How far a line is. ItemState in internal/chat, which explains each. */
export const chatItemStates = [
  'running',
  'done',
  'still_running',
  'denied',
  'unanswered',
  'taken_over',
  'failed',
  'interrupted',
  'unfinished',
  'removed',
] as const
export type ChatItemState = (typeof chatItemStates)[number]

/** Whose turn it is. Turn in internal/chat. */
export const chatTurns = ['idle', 'working', 'retrying', 'stopping'] as const
export type ChatTurn = (typeof chatTurns)[number]

/** Why an answer ended early. Each has a text under `chat.failures`. */
export const chatFailureKinds = [
  'stopped',
  'signed_out',
  'limit_reached',
  'offline',
  'overloaded',
  'model_unavailable',
  'not_connected',
  'foreign_tool',
  'forgotten',
  'ended',
  'other',
] as const
export type ChatFailureKind = (typeof chatFailureKinds)[number]

/** One line of a chat. `position` counts from 0 and identifies it. */
export interface ChatItem {
  position: number
  kind: ChatItemKind
  state: ChatItemState
  /** What was said, the command, the query, the host of an AGENTS.md, or the file or table it is about. */
  text: string
  /** The files the user sent with it. */
  attachments: readonly ChatAttachment[]
  /**
   * The name of the tool, such as `run_command`, or the skill a message of the user begins
   * with. Of a message between agents, the number of the other one, or empty when Pegasus
   * wrote it. Of an AGENTS.md that the agent read, the ID of its host. Of an agent
   * that was opened, its number, or empty until it has one.
   */
  tool: string
  /** What an agent that was opened answers with. Empty in any other line. */
  engine: ChatEngine
  /** The terminal it is about, or empty. */
  sessionId: TerminalSessionId
  /** Null until the command completed. */
  exitCode: number | null
  /** The connection to a database it is about, or empty. */
  connectionId: ConnectionId
  /** The database the agent named there, or empty. */
  database: string
  /** Null until the query returned its rows. */
  rowCount: number | null
}

/** `detail` is what Claude Code said about it, or empty. */
export interface ChatFailure {
  kind: ChatFailureKind
  detail: string
}

/** How much of what the agent can keep in mind a chat takes, in tokens. */
export interface ChatContextUse {
  used: number
  window: number
}

/** Identifies a message as long as it waits. */
export type ChatWaitingId = string

/** What the user sent while the agent worked, until the agent reads it. */
export interface ChatWaitingMessage {
  id: ChatWaitingId
  text: string
  attachments: readonly ChatAttachment[]
  /** The skill it begins with, or empty. One with a skill waits for the end of the answer. */
  skill: string
  /** Whether the agent was interrupted to read it. */
  isUrgent: boolean
  /** Whether the answer ended without it, so that it goes back to the field. */
  isReturned: boolean
}

/** The open chat. `revision` grows with every change. */
export interface ChatSnapshot {
  /** Whose chat it is. Each agent counts the revisions of its own. */
  agent: ChatAgentNumber
  revision: number
  id: ChatId
  title: string
  turn: ChatTurn
  failure: ChatFailure | null
  /** Null until the first answer since the chat was opened. */
  context: ChatContextUse | null
  /** The oldest first. */
  waiting: readonly ChatWaitingMessage[]
  items: readonly ChatItem[]
}

/** What is new in the open chat: `items` has only the lines that changed. */
export interface ChatChange extends ChatSnapshot {
  /** Text to add to the line at `position`. */
  growth: { position: number; text: string } | null
}

/** A chat in the list of earlier ones. */
export interface ChatSummary {
  id: ChatId
  title: string
  /** When the user last wrote in it, in milliseconds since 1970. */
  updatedAt: number
  /** How many agents come back with it, itself among them. */
  agents: number
}

/** What the user sends, and what answers it. `hostId` is empty when no tab is chosen. */
export interface ChatMessage extends ChatEngine {
  /** Can be empty with attachments. */
  text: string
  attachments: AttachmentId[]
  hostId: HostId
  directory: string
  /** The terminal of the tab, which the agent gets on the host. Empty with none. */
  sessionId: TerminalSessionId
}

/** Whether the user is signed in to Claude Code. SignIn in internal/claudecode. */
export type ClaudeSignIn = 'signed_in' | 'signed_out' | 'unknown'

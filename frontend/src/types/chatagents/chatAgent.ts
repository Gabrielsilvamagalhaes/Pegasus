import type { ChatEngine } from '../chat/chatEngine'
import type { TerminalSessionId } from '../terminal/terminal'

/** Tells the agents of the chat apart, from 1. 0 is nobody. AgentNumber in internal/chat. */
export type ChatAgentNumber = number

/** What an agent of the chat does. AgentState in internal/chat, which explains each. */
export const chatAgentStates = [
  'ready',
  'working',
  'waiting',
  'done',
  'stopped',
  'failed',
  'paused',
  'cut_off',
] as const
export type ChatAgentState = (typeof chatAgentStates)[number]

/** One agent of the chat. */
export interface ChatAgent {
  number: ChatAgentNumber
  /** What it was asked first in its chat, or empty. */
  title: string
  state: ChatAgentState
  /** The agents it waits for. */
  waitsFor: readonly ChatAgentNumber[]
  /** The agent that opened it, or 0 when the user did. */
  openedBy: ChatAgentNumber
  /** Null while it answers with what the user chose for all. */
  ownEngine: ChatEngine | null
  /** The terminals it works in. */
  sessions: readonly TerminalSessionId[]
  /** How its requests name it, or empty before it came. */
  client: string
}

/** The agents of the chat. Without the experiment there is one, and nothing shows it. */
export interface ChatAgentsStatus {
  isSeveral: boolean
  /** Whether they wrote to each other so often that they wait for the user. */
  isPaused: boolean
  /** Whether agents that came back with work left wait until the user lets them go on. */
  isResting: boolean
  /** Whether an agent can open others. */
  canOpen: boolean
  /** The one whose chat is open. */
  front: ChatAgentNumber
  /** How many there can be. */
  max: number
  agents: readonly ChatAgent[]
  /** The ones that came back with the chat the user opened last, until they write. */
  cameBack: readonly ChatAgentNumber[]
  /** The ones the user closed and can bring back. */
  closed: readonly ChatAgentNumber[]
}

/** How the bar of the agents looks. */
export const agentsBarLooks = ['full', 'minimal'] as const
export type AgentsBarLook = (typeof agentsBarLooks)[number]

/** What the user chose for the bar of the agents. */
export interface AgentsBarChoice {
  look: AgentsBarLook
  isShown: boolean
}

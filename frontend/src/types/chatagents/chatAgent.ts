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
  /** The terminals it works in. */
  sessions: readonly TerminalSessionId[]
}

/** The agents of the chat. Without the experiment there is one, and nothing shows it. */
export interface ChatAgentsStatus {
  isSeveral: boolean
  /** Whether they wrote to each other so often that they wait for the user. */
  isPaused: boolean
  /** The one whose chat is open. */
  front: ChatAgentNumber
  /** How many there can be. */
  max: number
  agents: readonly ChatAgent[]
}

/** How the bar of the agents looks. */
export const agentsBarLooks = ['full', 'minimal'] as const
export type AgentsBarLook = (typeof agentsBarLooks)[number]

/** What the user chose for the bar of the agents. */
export interface AgentsBarChoice {
  look: AgentsBarLook
  isShown: boolean
}

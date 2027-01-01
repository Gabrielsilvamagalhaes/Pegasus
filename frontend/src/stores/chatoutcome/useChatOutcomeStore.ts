import { defineStore } from 'pinia'
import { type ComputedRef, computed, type ShallowRef, shallowRef } from 'vue'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import type { ChatOutcome, ChatOutcomeKind } from '../../types/chatoutcome/chatOutcome'

/** What the agents finished and the user has not looked at. */
export interface ChatOutcomeStore {
  unread: Readonly<ShallowRef<ReadonlyMap<ChatAgentNumber, ChatOutcomeKind>>>
  /** The one that a corner of the window tells of, or null. */
  told: Readonly<ShallowRef<ChatOutcome | null>>
  hasFailed: ComputedRef<boolean>
  add(outcome: ChatOutcome): void
  /** Shows the outcome in the corner, in the place of an earlier one. */
  tell(outcome: ChatOutcome): void
  dismiss(): void
  /** The user looks at the chat of this agent. */
  read(agent: ChatAgentNumber): void
  /** Forgets agents that are closed. */
  keepOnly(agents: readonly ChatAgentNumber[]): void
}

/**
 * The answers that wait for the user, for the marks that lead to them.
 *
 * @example const { unread } = storeToRefs(useChatOutcomeStore())
 */
export const useChatOutcomeStore = defineStore('chatOutcome', (): ChatOutcomeStore => {
  const unread = shallowRef<ReadonlyMap<ChatAgentNumber, ChatOutcomeKind>>(new Map())
  const told = shallowRef<ChatOutcome | null>(null)
  const keep = (isKept: (agent: ChatAgentNumber) => boolean) => {
    const left = [...unread.value].filter(([agent]) => isKept(agent))
    if (left.length < unread.value.size) unread.value = new Map(left)
  }
  return {
    unread,
    told,
    hasFailed: computed(() => [...unread.value.values()].includes('failed')),
    add: ({ agent, kind }) => {
      unread.value = new Map([...unread.value, [agent, kind]])
    },
    tell: (outcome) => {
      told.value = outcome
    },
    dismiss: () => {
      told.value = null
    },
    read: (agent) => keep((each) => each !== agent),
    keepOnly: (agents) => keep((each) => agents.includes(each)),
  }
})

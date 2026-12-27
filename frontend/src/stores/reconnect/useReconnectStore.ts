import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { CallFailure } from '../../services/callFailure'
import type { ReconnectAttempt } from '../../types/reconnect/reconnect'
import type { TabId } from '../../types/tabs/tab'

/** The reconnections in flight or failed, by tab. No action takes a secret. */
export interface ReconnectStore {
  attempts: Ref<Map<TabId, ReconnectAttempt>>
  /** False when the tab is already connecting. */
  start(tabId: TabId): boolean
  fail(tabId: TabId, failure: CallFailure): void
  /** Forgets the attempt, after a success or a cancellation. */
  finish(tabId: TabId): void
}

/**
 * Outlives the layer over the terminal, which is drawn again for each session.
 *
 * @example const store = useReconnectStore(); if (store.start(tab.tabId)) await open()
 */
export const useReconnectStore = defineStore('reconnect', (): ReconnectStore => {
  const attempts = ref(new Map<TabId, ReconnectAttempt>())
  return {
    attempts,
    start: (tabId) => {
      if (attempts.value.get(tabId)?.connecting) return false
      attempts.value.set(tabId, { connecting: true, failure: null })
      return true
    },
    fail: (tabId, failure) => {
      attempts.value.set(tabId, { connecting: false, failure })
    },
    finish: (tabId) => {
      attempts.value.delete(tabId)
    },
  }
})

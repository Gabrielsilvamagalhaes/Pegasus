import type { LastTab, LastTabs } from '../../types/lasttabs/lastTab'
import { mostPanes, type SplitLayout, type SplitNode } from '../../types/tabs/split'
import { longestTabName } from '../../types/tabs/tab'
import { tabsIn } from '../tabs/splitLayout'

type Fields = Record<string, unknown>

/** How little of a split one of its parts can have. */
const leastShare = 0.05

function fieldsOf(value: unknown): Fields {
  return typeof value === 'object' && value !== null ? { ...value } : {}
}

function textOf(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

function listOf(value: unknown): unknown[] {
  return Array.isArray(value) ? value : []
}

function isPort(value: unknown): value is number {
  return Number.isInteger(value) && Number(value) >= 1 && Number(value) <= 65535
}

/** Null for a tab without a name of its own or a place to connect to. */
function readTab(saved: unknown): LastTab | null {
  const { port, isPrivate, ...rest } = fieldsOf(saved)
  const tab = {
    tabId: textOf(rest.tabId),
    sessionId: textOf(rest.sessionId),
    hostId: textOf(rest.hostId),
    label: textOf(rest.label),
    address: textOf(rest.address),
    user: textOf(rest.user),
    directory: textOf(rest.directory),
  }
  if (!tab.tabId || !tab.address || !tab.user || !isPort(port)) return null
  const customName = textOf(rest.customName).trim().slice(0, longestTabName) || undefined
  return { ...tab, customName, port, isPrivate: isPrivate === true }
}

function readLayout(saved: unknown): SplitLayout | null {
  if (typeof saved === 'string') return saved
  const { way, share, first, second } = fieldsOf(saved)
  const parts = [first, second].map((part) => (part ? readLayout(part) : null))
  if ((way !== 'row' && way !== 'column') || typeof share !== 'number') return null
  if (!(share >= leastShare && share <= 1 - leastShare) || !parts[0] || !parts[1]) return null
  return { way, share, first: parts[0], second: parts[1] }
}

/** Leaves out a split with a tab that is not there, or that is in two places. */
function readSplits(saved: unknown, tabs: readonly LastTab[]): SplitNode[] {
  const free = new Set(tabs.map(({ tabId }) => tabId))
  return listOf(saved).flatMap((one) => {
    const split = readLayout(one)
    if (!split || typeof split === 'string') return []
    const members = tabsIn(split)
    const isSound = members.length <= mostPanes && members.every((tabId) => free.delete(tabId))
    return isSound ? [split] : []
  })
}

/**
 * Reads the tabs of the last time as they were kept. What is not understood is left out:
 * a file that was changed by hand must not keep Pegasus from opening.
 *
 * @example readLastTabs(readStoredObject(window.localStorage, 'pegasus.tabs.last'))
 */
export function readLastTabs(saved: Fields): LastTabs {
  const read = listOf(saved.tabs).flatMap((one) => readTab(one) ?? [])
  const tabs = read.filter((tab, at) => read.findIndex(({ tabId }) => tabId === tab.tabId) === at)
  const active = tabs.find(({ tabId }) => tabId === saved.activeTabId)
  return { tabs, splits: readSplits(saved.splits, tabs), activeTabId: active?.tabId ?? null }
}

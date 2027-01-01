import { beforeEach, expect, test } from 'vitest'
import { type AgentPlaces, createLocalAgentPlacesStorage } from '../agentPlacesStorage'

beforeEach(() => localStorage.clear())

test('keeps the tab of each agent', () => {
  const places: AgentPlaces = new Map<number, 'none' | { tabId: string }>([
    [1, { tabId: 'tab-2' }],
    [3, 'none'],
  ])
  createLocalAgentPlacesStorage(localStorage).save(places)
  expect(createLocalAgentPlacesStorage(localStorage).load()).toEqual(places)
})

test('keeps whether the chat was on screen, which it was not at first', () => {
  const storage = createLocalAgentPlacesStorage(localStorage)
  expect(storage.wasPanelOpen()).toBe(false)
  storage.notePanelOpen(true)
  expect(createLocalAgentPlacesStorage(localStorage).wasPanelOpen()).toBe(true)
})

test.each(['', 'nonsense', '{"1":7,"2":{"tabId":4},"3":"front"}'])(
  'reads %j as nothing',
  (saved) => {
    localStorage.setItem('pegasus.chat.places', saved)
    expect(createLocalAgentPlacesStorage(localStorage).load()).toEqual(new Map())
  },
)

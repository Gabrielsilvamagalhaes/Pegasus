import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { useChatPanelStore } from '../useChatPanelStore'
import { useSidebarStore } from '../useSidebarStore'

beforeEach(() => setActivePinia(createPinia()))
afterEach(() => void vi.useRealTimers())

test('hiding the sidebar in a wide window does not call it over a narrow one', () => {
  const sidebar = useSidebarStore()
  sidebar.toggle(false)
  expect([sidebar.isHidden, sidebar.isOver]).toEqual([true, false])
  sidebar.toggle(true)
  expect([sidebar.isHidden, sidebar.isOver]).toEqual([true, true])
})

test('uncovering the terminal leaves a wide window as it is', () => {
  const sidebar = useSidebarStore()
  sidebar.toggle(false)
  sidebar.toggle(true)
  sidebar.uncover()
  expect([sidebar.isHidden, sidebar.isOver]).toEqual([true, false])
})

test('showing the chat asks for its field, also when it is open', () => {
  const chat = useChatPanelStore()
  chat.toggle()
  expect([chat.isOpen, chat.isFieldWanted]).toEqual([true, true])
  chat.isFieldWanted = false
  chat.show()
  expect([chat.isOpen, chat.isFieldWanted]).toEqual([true, true])
  chat.toggle()
  expect([chat.isOpen, chat.isFieldWanted]).toEqual([false, false])
})

test('forgets the keys of the dictation when no microphone took them', () => {
  vi.useFakeTimers()
  const chat = useChatPanelStore()
  chat.dictate()
  expect([chat.isOpen, chat.isDictationWanted]).toEqual([true, true])
  chat.isFieldWanted = false
  vi.advanceTimersByTime(2000)
  chat.dictate()
  vi.advanceTimersByTime(2000)
  expect([chat.isDictationWanted, chat.isFieldWanted]).toEqual([true, false])
  vi.advanceTimersByTime(1000)
  expect(chat.isDictationWanted).toBe(false)
})

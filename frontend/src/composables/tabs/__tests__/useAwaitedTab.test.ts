import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useAwaitedTab } from '../useAwaitedTab'

beforeEach(() => setActivePinia(createPinia()))

test('a tab is awaited until the user does something', () => {
  const target = new EventTarget()
  const awaitTab = useAwaitedTab(target)
  expect(awaitTab()()).toBe(true)
  const afterTyping = awaitTab()
  target.dispatchEvent(new Event('keydown'))
  expect(afterTyping()).toBe(false)
  const afterPicking = awaitTab()
  useTabStore().showNewConnection()
  expect(afterPicking()).toBe(false)
})

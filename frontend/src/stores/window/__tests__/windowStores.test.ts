import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { usePanelStore } from '../usePanelStore'
import { useSidebarStore } from '../useSidebarStore'

beforeEach(() => setActivePinia(createPinia()))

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

test('one panel is open at a time, and its own button closes it', () => {
  const panels = usePanelStore()
  panels.toggleHeaderPanel('audit')
  panels.toggleHeaderPanel('approvals')
  expect(panels.headerPanel).toBe('approvals')
  panels.toggleHeaderPanel('approvals')
  expect(panels.headerPanel).toBeNull()
})

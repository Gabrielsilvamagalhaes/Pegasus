import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useSplitStore } from '../useSplitStore'
import { useTabListStore } from '../useTabListStore'
import { useTabStore } from '../useTabStore'
import { useViewTabStore } from '../useViewTabStore'

beforeEach(() => setActivePinia(createPinia()))

/** Tabs a and b, the audit log, and the tab c, in the order they were opened. */
function openList() {
  const service = new FakeTerminalService()
  const tabs = useTabStore()
  const open = (id: string) => tabs.adopt(service, liveSession(id))
  const [a, b] = [open('a'), open('b')]
  useViewTabStore().open({ kind: 'audit' })
  const c = open('c')
  tabs.activate(a)
  const list = useTabListStore()
  const shown = () =>
    list.entries.map((entry) => (entry.kind === 'view' ? entry.key : entry.tabIds.join('+')))
  return { service, tabs, split: useSplitStore(), list, shown, a, b, c }
}

test('terminals and views are in one list, and a new tab goes to its end', () => {
  const { service, tabs, list, shown, a, b, c } = openList()
  expect(shown()).toEqual([a, b, 'audit', c])
  list.moveTo('audit', 0)
  const d = tabs.adopt(service, liveSession('d'))
  expect(shown()).toEqual(['audit', a, b, c, d])
  useViewTabStore().close('audit')
  expect(tabs.order).toEqual([a, b, c, d])
})

test('a split moves whole, by any of its tabs', () => {
  const { split, list, shown, a, b, c } = openList()
  split.place(c, { tabId: a, side: 'right' })
  expect(shown()).toEqual([`${a}+${c}`, b, 'audit'])
  list.moveBy(c, 1)
  expect(shown()).toEqual([b, `${a}+${c}`, 'audit'])
  list.moveTo(a, 3)
  expect(shown()).toEqual([b, 'audit', `${a}+${c}`])
})

test('the order on screen of a split does not move it', () => {
  const { split, shown, a, b, c } = openList()
  split.place(c, { tabId: a, side: 'left' })
  expect(shown()).toEqual([`${c}+${a}`, b, 'audit'])
})

test('a tab leaves its split for a place in the list', () => {
  const { tabs, split, list, shown, a, b, c } = openList()
  split.place(b, { tabId: a, side: 'right' })
  list.takeOutTo(a, 3)
  expect(shown()).toEqual([b, 'audit', c, a])
  expect([tabs.splits, tabs.activeTabId]).toEqual([[], b])
})

test('nothing moves past the ends, and the pane that waits for a choice is no tab', () => {
  const { tabs, split, list, a, b, c } = openList()
  expect([list.canStep(a, -1), list.canStep(a, 1), list.canStep(c, 1)]).toEqual([
    false,
    true,
    false,
  ])
  list.moveBy(c, 1)
  list.moveBy('gone', 1)
  expect(tabs.order).toEqual([a, b, 'audit', c])
  split.openNewPane()
  list.moveBy(a, 1)
  expect(tabs.order).toEqual([b, a, 'audit', c])
})

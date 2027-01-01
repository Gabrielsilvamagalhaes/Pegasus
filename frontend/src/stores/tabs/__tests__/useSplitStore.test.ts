import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { tabsIn } from '../../../services/tabs/splitLayout'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { newPaneId } from '../../../types/tabs/split'
import { useOpenFilesStore } from '../../files/useOpenFilesStore'
import { useSplitStore } from '../useSplitStore'
import { useTabStore } from '../useTabStore'

beforeEach(() => setActivePinia(createPinia()))

/** Tabs a to e, with a in front. */
function openTabs() {
  const service = new FakeTerminalService()
  const tabs = useTabStore()
  const ids = ['a', 'b', 'c', 'd', 'e'].map((id) => tabs.adopt(service, liveSession(id)))
  const [a = '', b = '', c = '', d = '', e = ''] = ids
  tabs.activate(a)
  return { service, tabs, split: useSplitStore(), a, b, c, d, e }
}

/** a at the left; b over c at the right, with c in front. */
function threePanes() {
  const opened = openTabs()
  const { split, a, b, c } = opened
  split.place(b, { tabId: a, side: 'right' })
  split.place(c, { tabId: b, side: 'down' })
  return opened
}

test('one tab takes the whole area', () => {
  const { split, a, b } = openTabs()
  expect(split.isVisible(a)).toBe(true)
  expect(split.isVisible(b)).toBe(false)
  expect(split.boxOf(a)).toBeNull()
  expect(split.boxes.lines).toEqual([])
})

test('a placed tab shows beside the other and gets the keyboard', () => {
  const { split, tabs, a, b, c, d, e } = threePanes()
  expect(tabs.activeTabId).toBe(c)
  expect([a, b, c, d, e].map(split.isVisible)).toEqual([true, true, true, false, false])
  expect(split.boxOf(c)).toEqual({ left: 0.5, top: 0.5, width: 0.5, height: 0.5 })
  expect(split.groups).toEqual([[a, b, c], [d], [e]])
})

test('a split keeps its size while another tab is on screen', () => {
  const { split, tabs, a, d } = threePanes()
  tabs.activate(d)
  expect(split.isVisible(a)).toBe(false)
  expect(split.boxOf(a)?.width).toBe(0.5)
  expect(split.boxOf(d)).toBeNull()
  tabs.activate(a)
  expect(split.boxes.panes.size).toBe(3)
})

test('at most 4 terminals fit, and one of them can still move', () => {
  const { split, tabs, a, d, e } = threePanes()
  split.place(d, { tabId: a, side: 'down' })
  expect(split.canSplit).toBe(false)
  expect(split.fits(e, a)).toBe(false)
  split.place(e, { tabId: a, side: 'left' })
  expect(tabs.activeTabId).toBe(d)
  expect(split.fits(a, d)).toBe(true)
  expect(split.fits(a, a)).toBe(false)
  split.place(a, { tabId: d, side: 'right' })
  expect(split.boxes.panes.size).toBe(4)
})

test('a tab leaves its split for another one', () => {
  const { split, tabs, a, b, c, d, e } = threePanes()
  split.place(e, { tabId: d, side: 'right' })
  split.place(a, { tabId: e, side: 'right' })
  expect(tabs.splits.map(tabsIn)).toEqual([
    [b, c],
    [d, e, a],
  ])
})

test('swapping two tabs keeps them side by side', () => {
  const { split, tabs, a, b } = openTabs()
  split.place(b, { tabId: a, side: 'right' })
  split.place(b, { tabId: a, side: 'left' })
  expect(tabs.splits.map(tabsIn)).toEqual([[b, a]])
})

test('a tab taken out stays open and the others stay on screen', () => {
  const { split, tabs, a, b, c, d, e } = threePanes()
  split.takeOut(c)
  expect(tabs.activeTabId).toBe(b)
  expect(split.groups).toEqual([[a, b], [c], [d], [e]])
  split.takeOut(a)
  expect(tabs.activeTabId).toBe(b)
  expect(tabs.splits).toEqual([])
})

test('the new pane waits at the right of the terminal in front', () => {
  const { split, tabs, a, b } = openTabs()
  split.openNewPane()
  expect(split.isChoosing).toBe(true)
  expect(split.canSplit).toBe(false)
  expect(split.groups[0]).toEqual([a, newPaneId])
  expect(split.boxOf(a)?.width).toBe(0.5)
  split.arrive(b)
  expect(split.isChoosing).toBe(false)
  expect(tabs.activeTabId).toBe(b)
  expect(tabs.splits.map(tabsIn)).toEqual([[a, b]])
})

test('without a new pane what arrives takes the area', () => {
  const { split, tabs, b } = openTabs()
  split.arrive(b)
  expect(tabs.activeTabId).toBe(b)
  expect(tabs.splits).toEqual([])
})

test.each<[string, (opened: ReturnType<typeof openTabs>) => unknown]>([
  ['cancels', ({ split }) => split.cancelNewPane()],
  ['goes to another tab', ({ tabs, b }) => tabs.activate(b)],
  ['goes back to the terminal beside it', ({ tabs, a }) => tabs.activate(a)],
  ['opens a view', ({ tabs }) => tabs.showView('audit')],
  ['closes the terminal beside it', ({ tabs, service, a }) => tabs.close(service, a)],
])('the new pane goes away when the user %s', (_, leave) => {
  const opened = openTabs()
  opened.split.openNewPane()
  leave(opened)
  expect(opened.split.isChoosing).toBe(false)
  opened.split.arrive(opened.c)
  expect(opened.tabs.splits).toEqual([])
})

test('no new pane opens without a terminal, or under a layer', () => {
  const { split, tabs } = openTabs()
  tabs.covered = true
  split.openNewPane()
  expect(split.isChoosing).toBe(false)
  tabs.covered = false
  tabs.showNewConnection()
  expect(split.canSplit).toBe(false)
  split.openNewPane()
  expect(split.isChoosing).toBe(false)
})

test('an enlarged terminal hides the others until the user leaves the split', () => {
  const { split, tabs, a, b, c, d } = threePanes()
  split.enlarge(b)
  expect([...split.boxes.panes.keys()]).toEqual([b])
  expect(split.isAlone).toBe(true)
  expect(split.boxOf(a)).toBeNull()
  tabs.activate(c)
  expect([...split.boxes.panes.keys()]).toEqual([c])
  tabs.activate(d)
  tabs.activate(c)
  expect(split.isAlone).toBe(false)
  split.toggleEnlarged()
  expect(split.isAlone).toBe(true)
  split.toggleEnlarged()
  expect(split.isAlone).toBe(false)
})

test('a tab by itself cannot be enlarged', () => {
  const { split, b } = openTabs()
  split.toggleEnlarged()
  expect(split.isEnlarged).toBe(false)
  split.enlarge(b)
  expect(split.isEnlarged).toBe(false)
})

test('an open file gives the area to its terminal until it closes', () => {
  const { split, tabs, a } = threePanes()
  const files = useOpenFilesStore()
  tabs.activate(a)
  const file = files.add(a, '/etc/hosts')
  expect(split.isAlone).toBe(true)
  expect(split.boxOf(a)).toBeNull()
  files.close(file)
  expect(split.isAlone).toBe(false)
})

test('a narrow window shows one at a time', () => {
  const { split, a, c } = threePanes()
  split.isNarrow = true
  expect([...split.boxes.panes.keys()]).toEqual([c])
  expect(split.boxOf(a)).toBeNull()
})

test('goes to the terminal beside', () => {
  const { split, tabs, a, b, c } = threePanes()
  split.goTo('up')
  expect(tabs.activeTabId).toBe(b)
  split.goTo('left')
  expect(tabs.activeTabId).toBe(a)
  split.goTo('left')
  expect(tabs.activeTabId).toBe(a)
  split.goTo('right')
  expect([b, c]).toContain(tabs.activeTabId)
})

test('changes the size of the split on screen alone', () => {
  const { split, tabs, a, d, e } = threePanes()
  split.place(e, { tabId: d, side: 'right' })
  tabs.activate(a)
  split.resize([], 0.3)
  expect(split.boxOf(a)?.width).toBe(0.3)
  expect(split.boxOf(d)?.width).toBe(0.5)
})

import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import { FakeResizeObserver } from '../../../composables/approval/__tests__/FakeResizeObserver'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useSplitStore } from '../../../stores/tabs/useSplitStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { mountWorkspace } from './mountWorkspace'

enableAutoUnmount(afterEach)
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

/** A window with the tabs web, db and ci, and web in front. */
async function mountTabs() {
  const mounted = await mountWorkspace({ decorations: [], overlays: [] })
  const tabs = useTabStore()
  const [web = '', db = '', ci = ''] = ['web', 'db', 'ci'].map((name) =>
    tabs.adopt(mounted.terminal, liveSession(name, { label: name })),
  )
  tabs.activate(web)
  await flushPromises()
  const { wrapper } = mounted
  const shown = () =>
    wrapper
      .findAll('.panel:not(.hidden)')
      .map((panel) => panel.attributes('data-panel'))
      .sort()
  return { ...mounted, tabs, split: useSplitStore(), web, db, ci, shown }
}

type Mounted = Awaited<ReturnType<typeof mountTabs>>

/** web at the left of db, which has the keyboard. */
async function mountPair() {
  const mounted = await mountTabs()
  mounted.split.place(mounted.db, { tabId: mounted.web, side: 'right' })
  await flushPromises()
  return mounted
}

/** happy-dom has no layout: the terminals take 1000 by 500 pixels, and the list is beside them. */
function useAreaLayout(): void {
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    return this.closest('.tabs') ? new DOMRect(1990, 0, 200, 500) : new DOMRect(0, 0, 1000, 500)
  })
}

async function pointer(type: string, x: number, y: number, target: EventTarget = window) {
  const at = { clientX: x, clientY: y, button: 0, bubbles: true }
  target.dispatchEvent(new PointerEvent(type, at))
  await flushPromises()
}

/** Holds the tab and moves it over the terminals, without letting go. */
async function dragTab({ wrapper }: Mounted, tabId: string, x: number, y: number) {
  useAreaLayout()
  await pointer('pointerdown', 2000, 0, wrapper.get(`[data-tab=${tabId}] .open`).element)
  await pointer('pointermove', x, y)
}

test('the button opens a pane that asks what opens, with another terminal there first', async () => {
  const { wrapper, click, shown, web } = await mountTabs()
  await click('[name=split-right]')
  const field = wrapper.get('[name=new-pane-choice]')
  expect(document.activeElement).toBe(field.element)
  expect(wrapper.findAll('.new-pane [role=option] .title').map((title) => title.text())).toEqual([
    'Another terminal on web',
    'db',
    'ci',
  ])
  expect(shown()).toEqual([web])
  await field.trigger('keydown', { key: 'Escape' })
  expect(wrapper.find('.new-pane').exists()).toBe(false)
})

test('an open tab that is picked moves into the new pane', async () => {
  const { wrapper, click, shown, tabs, web, db } = await mountTabs()
  await click('[name=split-right]')
  await wrapper.get('[name=new-pane-choice]').setValue('db')
  await wrapper.get('[name=new-pane-choice]').trigger('keydown', { key: 'Enter' })
  await flushPromises()
  expect(shown()).toEqual([web, db].sort())
  expect(tabs.activeTabId).toBe(db)
  expect(wrapper.get('[role=group]').attributes('aria-label')).toBe('Side by side: web, db')
})

test('another terminal on a server that is not saved asks for its password', async () => {
  const { wrapper, click, split, terminal, shown } = await mountTabs()
  await click('[name=split-right]')
  await click('.new-pane [role=option]')
  const password = wrapper.get<HTMLInputElement>('.new-pane [name=password]')
  expect(document.activeElement).toBe(password.element)
  password.element.value = 's3cret'
  await wrapper.get('.new-pane form').trigger('submit')
  await flushPromises()
  expect(terminal.logins.map(({ address, password: typed }) => [address, typed])).toEqual([
    ['10.0.0.1', 's3cret'],
  ])
  expect(split.isChoosing).toBe(false)
  expect(shown()).toHaveLength(2)
})

test('another terminal on a saved host connects as a click on the host does', async () => {
  const { click, tabs, terminal } = await mountTabs()
  const hosts = useHostStore()
  const host = {
    id: 'host-1',
    name: 'prod',
    address: '10.0.0.1',
    port: 22,
    user: 'root',
    tags: [],
  } as unknown as (typeof hosts.hosts)[number]
  hosts.hosts = [host]
  tabs.activate(tabs.adopt(terminal, liveSession('p', { hostId: 'host-1', label: 'prod' })))
  await flushPromises()
  await click('.panel:not(.hidden) [name=split-right]')
  await click('.new-pane [role=option]')
  expect(hosts.requested?.id).toBe('host-1')
})

test('the terminal that the user goes into is the one in front', async () => {
  const { wrapper, tabs, web } = await mountPair()
  await wrapper.get(`[data-panel=${web}] .pane`).trigger('focusin')
  expect(tabs.activeTabId).toBe(web)
  expect(wrapper.get('.pane-heading.focused').text()).toContain('web')
  // One bar for all: the one of the terminal in front.
  expect(wrapper.findAll('.panel:not(.hidden) .bar:not(.hidden)')).toHaveLength(1)
})

test('takes a terminal out, and enlarges one', async () => {
  const { wrapper, click, shown, web, db, tabs } = await mountPair()
  await click(`[data-panel=${web}] [name=enlarge-terminal]`)
  expect(shown()).toEqual([web])
  expect(wrapper.findAll('[name=show-terminal]').map((tab) => tab.text())).toEqual(['web', 'db'])
  await wrapper.findAll('[name=show-terminal]')[1]?.trigger('click')
  expect(shown()).toEqual([db])
  await click('[name=show-all]')
  expect(shown()).toEqual([web, db].sort())
  await click(`[data-panel=${db}] [name=take-out]`)
  expect(shown()).toEqual([web])
  expect(tabs.tabs).toHaveLength(3)
})

test('the line between two terminals moves by the arrows and goes back to the middle', async () => {
  const { wrapper, split, web } = await mountPair()
  useAreaLayout()
  const line = wrapper.get('[role=separator]')
  await line.trigger('keydown', { key: 'ArrowRight' })
  expect(split.boxOf(web)?.width).toBeCloseTo(0.53)
  await line.trigger('dblclick')
  expect(split.boxOf(web)?.width).toBe(0.5)
  Object.assign(line.element, { setPointerCapture: () => {} })
  await pointer('pointerdown', 500, 10, line.element)
  await pointer('pointermove', 700, 10, line.element)
  expect(split.boxOf(web)?.width).toBeCloseTo(0.7)
  // A terminal keeps 220 pixels.
  await pointer('pointermove', 990, 10, line.element)
  expect(split.boxOf(web)?.width).toBeCloseTo(0.78)
  await pointer('pointerup', 990, 10, line.element)
  await pointer('pointermove', 500, 10, line.element)
  expect(split.boxOf(web)?.width).toBeCloseTo(0.78)
})

test('a tab dragged to the lower half goes there', async () => {
  const mounted = await mountTabs()
  const { wrapper, split, tabs, db } = mounted
  await dragTab(mounted, db, 500, 480)
  expect(wrapper.get('.half').text()).toBe('db goes here')
  expect(document.querySelector('.ghost')?.textContent).toContain('db')
  await pointer('pointerup', 500, 480)
  expect(split.boxOf(db)).toEqual({ left: 0, top: 0.5, width: 1, height: 0.5 })
  expect(tabs.activeTabId).toBe(db)
  expect(document.querySelector('.ghost')).toBeNull()
})

test('Esc gives up a drag, and the blur of a field does not', async () => {
  const mounted = await mountTabs()
  await dragTab(mounted, mounted.db, 500, 480)
  mounted.wrapper.element.parentElement?.dispatchEvent(new FocusEvent('blur'))
  await flushPromises()
  expect(mounted.wrapper.find('.half').exists()).toBe(true)
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
  await pointer('pointerup', 500, 480)
  expect(mounted.tabs.splits).toEqual([])
})

test('a press that hardly moves, and one on the button to close, drag nothing', async () => {
  const mounted = await mountTabs()
  const { wrapper, db } = mounted
  await dragTab(mounted, db, 2003, 2)
  expect(wrapper.find('.drop-zone').exists()).toBe(false)
  await pointer('pointerup', 2003, 2)
  await pointer('pointerdown', 2000, 0, wrapper.get(`[data-tab=${db}] .close`).element)
  await pointer('pointermove', 500, 480)
  expect(wrapper.find('.drop-zone').exists()).toBe(false)
})

test('a fifth terminal is told that there is no room', async () => {
  const mounted = await mountPair()
  const { wrapper, split, tabs, terminal, db, ci, web } = mounted
  split.place(ci, { tabId: db, side: 'down' })
  const more = ['x', 'y'].map((id) => tabs.adopt(terminal, liveSession(id)))
  split.place(more[0] ?? '', { tabId: web, side: 'down' })
  await flushPromises()
  expect(wrapper.get('.panel:not(.hidden) [name=split-right]').attributes('title')).toBe(
    'Up to 4 terminals side by side',
  )
  await dragTab(mounted, more[1] ?? '', 10, 250)
  expect(wrapper.get('.drop-zone [role=status]').text()).toContain('Up to 4 terminals fit')
  await pointer('pointerup', 10, 250)
  expect(split.boxes.panes.size).toBe(4)
})

test('a narrow workspace shows one terminal at a time', async () => {
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
  const { wrapper, shown, db } = await mountPair()
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(400)
  FakeResizeObserver.resize()
  await flushPromises()
  expect(shown()).toEqual([db])
  expect(wrapper.find('.strip').exists()).toBe(true)
  expect(wrapper.find('[name=show-all]').exists()).toBe(false)
})

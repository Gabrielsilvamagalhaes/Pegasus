import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useSplitStore } from '../../../stores/tabs/useSplitStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../../stores/tabs/useViewTabStore'
import { mountWorkspace } from './mountWorkspace'

enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())

const rowHeight = 50

/** happy-dom has no layout: the list is 200 wide with rows of 50, at the left of the terminals. */
function useListLayout(): void {
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const list = this.closest('.tabs')
    if (!list) return new DOMRect(200, 0, 1000, 500)
    const row = [...list.querySelectorAll('.entry')].indexOf(this)
    return row < 0 ? new DOMRect(0, 0, 200, 500) : new DOMRect(0, row * rowHeight, 200, rowHeight)
  })
}

/** A window with the terminals web, db and ci, the audit log after them, and web in front. */
async function mountList() {
  useListLayout()
  const mounted = await mountWorkspace({ decorations: [], overlays: [] })
  const { wrapper, terminal } = mounted
  const tabs = useTabStore()
  const [web = '', db = '', ci = ''] = ['web', 'db', 'ci'].map((name) =>
    tabs.adopt(terminal, liveSession(name, { label: name })),
  )
  useViewTabStore().open({ kind: 'audit' })
  tabs.activate(web)
  await flushPromises()
  const names = () =>
    wrapper.findAll('.entry').map((entry) =>
      entry
        .findAll('.tab .title')
        .map((title) => title.text())
        .join('+'),
    )
  return { ...mounted, tabs, split: useSplitStore(), names, web, db, ci }
}

type Mounted = Awaited<ReturnType<typeof mountList>>

async function pointer(type: string, x: number, y: number, target: EventTarget = window) {
  const at = { clientX: x, clientY: y, button: 0, bubbles: true }
  target.dispatchEvent(new PointerEvent(type, at))
  await flushPromises()
}

/** Holds what the selector finds and moves it, without letting go. */
async function drag({ wrapper }: Mounted, selector: string, x: number, y: number) {
  await pointer('pointerdown', 150, 1000, wrapper.get(selector).element)
  await pointer('pointermove', x, y)
}

const ghost = () => document.querySelector('.ghost')?.textContent?.trim()
const rowOf = (tabId: string) => `[data-tab=${tabId}] .open`

async function typeName({ wrapper }: Mounted, name: string, key: string) {
  const field = wrapper.get('[name=tab-name]')
  await field.setValue(name)
  await field.trigger('keydown', { key })
  await flushPromises()
}

test('a tab dragged in the list lands where the line is', async () => {
  const mounted = await mountList()
  const { wrapper, names, ci, tabs, web } = mounted
  await drag(mounted, rowOf(ci), 50, 60)
  expect(wrapper.findAll('.entry')[1]?.classes()).toContain('lands-before')
  expect(wrapper.findAll('.entry')[2]?.classes()).toContain('moving')
  expect(ghost()).toBe('ci')
  await pointer('pointerup', 50, 60)
  expect(names()).toEqual(['web', 'ci', 'db', 'Audit log'])
  expect([ghost(), tabs.activeTabId]).toEqual([undefined, web])
})

test('a view moves too, and never over a terminal', async () => {
  const mounted = await mountList()
  const { wrapper, names, tabs } = mounted
  await drag(mounted, '[data-view=audit] .open', 600, 480)
  expect(wrapper.find('.drop-zone').exists()).toBe(false)
  await pointer('pointerup', 600, 480)
  expect(tabs.splits).toEqual([])
  await drag(mounted, '[data-view=audit] .open', 50, 5)
  expect(ghost()).toBe('Audit log')
  await pointer('pointerup', 50, 5)
  expect(names()).toEqual(['Audit log', 'web', 'db', 'ci'])
})

test('a split moves whole by its row, and one tab leaves it by its heading', async () => {
  const mounted = await mountList()
  const { split, names, web, db } = mounted
  split.place(db, { tabId: web, side: 'right' })
  await flushPromises()
  await drag(mounted, rowOf(web), 50, 160)
  expect(ghost()).toBe('web, db')
  // Over the terminals the same drag is of one tab.
  await pointer('pointermove', 1100, 250)
  expect(ghost()).toBe('web')
  await pointer('pointermove', 50, 160)
  await pointer('pointerup', 50, 160)
  expect(names()).toEqual(['ci', 'Audit log', 'web+db'])
  await drag(mounted, `[data-panel=${db}] .pane-heading`, 50, 5)
  await pointer('pointerup', 50, 5)
  expect(names()).toEqual(['db', 'ci', 'Audit log', 'web'])
})

test('let go of where it is, or outside the list, a tab stays', async () => {
  const mounted = await mountList()
  const { wrapper, names, db } = mounted
  await drag(mounted, rowOf(db), 50, 110)
  expect(wrapper.find('.lands-before, .lands-after').exists()).toBe(false)
  await pointer('pointerup', 50, 110)
  await drag(mounted, rowOf(db), 50, 900)
  await pointer('pointerup', 50, 900)
  await drag(mounted, rowOf(db), 50, 5)
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
  await pointer('pointerup', 50, 5)
  expect(names()).toEqual(['web', 'db', 'ci', 'Audit log'])
})

test('a double click renames a tab, and an empty name gives it back its own', async () => {
  const mounted = await mountList()
  const { wrapper, names, tabs, db } = mounted
  await wrapper.get(rowOf(db)).trigger('dblclick')
  const field = wrapper.get<HTMLInputElement>('[name=tab-name]')
  expect([document.activeElement, field.element.value]).toEqual([field.element, 'db'])
  await typeName(mounted, 'Checkout errors', 'Enter')
  expect(names()[1]).toBe('Checkout errors')
  expect(wrapper.get(`[data-tab=${db}] .detail`).text()).toContain('db')
  await wrapper.get(rowOf(db)).trigger('keydown', { key: 'F2' })
  await wrapper.get('[name=tab-name]').setValue('')
  expect(wrapper.get('.naming p').text()).toBe('Empty: back to db')
  await typeName(mounted, '', 'Enter')
  expect([names()[1], tabs.tabs[1]?.customName]).toEqual(['db', undefined])
})

test('Esc leaves the name as it was, and a click elsewhere saves it', async () => {
  const mounted = await mountList()
  const { wrapper, names, db } = mounted
  await wrapper.get(rowOf(db)).trigger('dblclick')
  await typeName(mounted, 'nope', 'Escape')
  expect(names()[1]).toBe('db')
  await wrapper.get(rowOf(db)).trigger('dblclick')
  await wrapper.get('[name=tab-name]').setValue('Replica')
  wrapper.get<HTMLElement>('[name=new-tab]').element.focus()
  await flushPromises()
  expect(names()[1]).toBe('Replica')
  expect(document.activeElement).toBe(wrapper.get('[name=new-tab]').element)
})

test('the menu of a tab renames, moves and closes it', async () => {
  const mounted = await mountList()
  const { wrapper, click, names, terminal, web } = mounted
  const openMenu = (selector: string) => wrapper.get(selector).trigger('contextmenu')
  await openMenu(rowOf(web))
  expect(wrapper.get('[name=move-tab-up]').attributes('disabled')).toBeDefined()
  expect(wrapper.get('[name=rename-tab] kbd').text()).toBe('Ctrl+Shift+R')
  await click('[name=move-tab-down]')
  expect(names()).toEqual(['db', 'web', 'ci', 'Audit log'])
  await openMenu(rowOf(web))
  await click('[name=rename-tab]')
  expect(wrapper.find('[name=tab-name]').exists()).toBe(true)
  await typeName(mounted, 'Shop', 'Enter')
  await openMenu(rowOf(web))
  await click('[name=menu-close-tab]')
  expect(terminal.closed).toEqual(['web'])
})

test('the menu of a view has no name to change', async () => {
  const { wrapper, click, names } = await mountList()
  await wrapper.get('[data-view=audit] .open').trigger('contextmenu')
  expect(wrapper.findAll('[role=menuitem]').map((item) => item.attributes('name'))).toEqual([
    'move-tab-up',
    'move-tab-down',
    'menu-close-tab',
  ])
  await click('[name=menu-close-tab]')
  expect(names()).toEqual(['web', 'db', 'ci'])
})

test('a long list scrolls while a tab is held at its edge', async () => {
  const mounted = await mountList()
  const { wrapper, web } = mounted
  const list = wrapper.get<HTMLElement>('.tabs [role=tablist]').element
  // Without a layout nothing overflows, and happy-dom keeps the scroll at 0.
  Object.defineProperty(list, 'scrollTop', { value: 0, writable: true })
  await drag(mounted, rowOf(web), 50, 495)
  await vi.waitFor(() => expect(list.scrollTop).toBeGreaterThan(0))
  await pointer('pointermove', 50, 250)
  const held = list.scrollTop
  await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
  expect(list.scrollTop).toBe(held)
  await pointer('pointerup', 50, 250)
})

test('with the name saved, the keys go to the terminal of the tab in front', async () => {
  const mounted = await mountList()
  const { wrapper, web } = mounted
  const keys = document.createElement('textarea')
  wrapper.get(`[data-panel=${web}] .screen`).element.append(keys)
  // A click leaves the focus on the row in WebKitGTK, and what was typed next got lost.
  await wrapper.get(rowOf(web)).trigger('dblclick')
  await typeName(mounted, 'Shop', 'Enter')
  await vi.waitFor(() => expect(document.activeElement).toBe(keys))
})

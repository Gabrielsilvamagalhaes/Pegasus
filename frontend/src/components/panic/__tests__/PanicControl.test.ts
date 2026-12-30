import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakePanicService } from '../../../services/panic/__tests__/FakePanicService'
import { panicServiceKey } from '../../../services/panic/panicService'
import PanicControl from '../PanicControl.vue'

/** Longer than the time a new question ignores clicks. */
const read = () => vi.advanceTimersByTimeAsync(1000)

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

async function mountControl(service: FakePanicService) {
  const wrapper = mount(PanicControl, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: { [panicServiceKey as symbol]: service },
    },
  })
  await flushPromises()
  const click = async (name: string) => {
    await read()
    await wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  const has = (name: string) => wrapper.find(`[name=${name}]`).exists()
  return { wrapper, click, has }
}

test('one click blocks, without a question first, and offers Ctrl+C', async () => {
  const service = new FakePanicService()
  const { wrapper, click, has } = await mountControl(service)
  await click('panic-stop')
  expect(service.current.blocked).toBe(true)
  expect(wrapper.text()).toContain('Agent blocked')
  expect(wrapper.text()).toContain(
    'Send Ctrl+C to the tabs the agent opened, and to those you share',
  )
  await click('panic-accept')
  expect(wrapper.get('[role=status]').text()).toBe('Ctrl+C sent to 2 tabs.')
  expect(has('panic-allow')).toBe(true)
})

test('leaving the tabs alone sends nothing', async () => {
  const service = new FakePanicService()
  const { click } = await mountControl(service)
  await click('panic-stop')
  await click('panic-refuse')
  expect(service.calls).not.toContain('interruptAgentSessions')
  expect(service.current.blocked).toBe(true)
})

test('the agent is allowed again only after a confirmation', async () => {
  const service = new FakePanicService()
  service.current = { blocked: true, saved: true }
  const { click, has } = await mountControl(service)
  await click('panic-allow')
  expect(service.current.blocked).toBe(true)
  await click('panic-refuse')
  await click('panic-allow')
  await click('panic-accept')
  expect(service.current.blocked).toBe(false)
  expect(has('panic-stop')).toBe(true)
})

test('allowing the agent from the system tray asks here first', async () => {
  const service = new FakePanicService()
  const { wrapper, click } = await mountControl(service)
  service.stopFromTray()
  // Before the window read that the agent is stopped.
  service.wantAllowed()
  await flushPromises()
  expect(wrapper.text()).toContain('Let the agent act on your hosts again?')
  expect(service.current.blocked).toBe(true)
  await click('panic-accept')
  expect(service.current.blocked).toBe(false)
})

test('the button works while the state is still loading', async () => {
  const service = new FakePanicService()
  service.statusGate = new Promise(() => {})
  const { wrapper } = await mountControl(service)
  const stop = wrapper.get<HTMLButtonElement>('[name=panic-stop]')
  expect(stop.element.disabled).toBe(false)
  await stop.trigger('click')
  expect(service.calls).toContain('block')
})

test('a block that was not saved is told and can be saved again', async () => {
  const service = new FakePanicService()
  const cause = { code: 'panic.block_not_saved', detail: 'disk full' }
  service.failures = { block: new Error('rejected', { cause }) }
  const { wrapper, click, has } = await mountControl(service)
  await click('panic-stop')
  expect(wrapper.get('.failure').text()).toContain('could not be saved: disk full')
  expect(has('panic-save')).toBe(true)
  service.failures = {}
  await click('panic-save')
  expect(has('panic-save')).toBe(false)
})

test('never takes the focus from where the user types', async () => {
  const field = document.body.appendChild(document.createElement('input'))
  field.focus()
  const { wrapper } = await mountControl(new FakePanicService())
  const press = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
  wrapper.get('[name=panic-stop]').element.dispatchEvent(press)
  expect(press.defaultPrevented).toBe(true)
  expect(document.activeElement).toBe(field)
  field.remove()
})

/** What a second click at the same place hits: the right end of the first row. */
const underThePointer = (wrapper: Awaited<ReturnType<typeof mountControl>>['wrapper']) => {
  const buttons = wrapper.findAll('[data-row=actions] button')
  const hit = buttons.at(-1)
  if (!hit) throw new Error('no button in the first row; expected one')
  return hit
}

test('a double click on stop does not send Ctrl+C', async () => {
  const service = new FakePanicService()
  const { wrapper } = await mountControl(service)
  await wrapper.get('[name=panic-stop]').trigger('click')
  await underThePointer(wrapper).trigger('click')
  await read()
  await underThePointer(wrapper).trigger('click')
  await flushPromises()
  expect(service.calls).not.toContain('interruptAgentSessions')
})

test('a double click on allow does not allow the agent, however slow', async () => {
  const service = new FakePanicService()
  service.current = { blocked: true, saved: true }
  const { wrapper } = await mountControl(service)
  await wrapper.get('[name=panic-allow]').trigger('click')
  await underThePointer(wrapper).trigger('click')
  await read()
  await underThePointer(wrapper).trigger('click')
  await flushPromises()
  expect(service.calls).not.toContain('unblock')
})

test('the confirming button comes first, away from the pointer', async () => {
  const service = new FakePanicService()
  const { wrapper, click } = await mountControl(service)
  const names = () => wrapper.findAll('[data-row=actions] button').map((b) => b.attributes('name'))
  await click('panic-stop')
  expect(names()).toEqual(['panic-accept', 'panic-refuse'])
})

test('a question ignores clicks for a moment after it appears', async () => {
  const service = new FakePanicService()
  const { wrapper } = await mountControl(service)
  await wrapper.get('[name=panic-stop]').trigger('click')
  await vi.advanceTimersByTimeAsync(400)
  await wrapper.get('[name=panic-accept]').trigger('click')
  expect(service.calls).not.toContain('interruptAgentSessions')
  await read()
  await wrapper.get('[name=panic-accept]').trigger('click')
  expect(service.calls).toContain('interruptAgentSessions')
})

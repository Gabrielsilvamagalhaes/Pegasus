import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakePanicService } from '../../../services/panic/__tests__/FakePanicService'
import { panicServiceKey } from '../../../services/panic/panicService'
import PanicControl from '../PanicControl.vue'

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
  expect(wrapper.text()).toContain('Send Ctrl+C to the tabs the agent opened?')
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

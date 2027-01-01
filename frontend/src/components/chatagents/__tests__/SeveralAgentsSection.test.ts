import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { chatAgentsServiceKey } from '../../../services/chatagents/chatAgentsService'
import SeveralAgentsSection from '../SeveralAgentsSection.vue'

beforeEach(() => setActivePinia(createPinia()))

async function mountSetting(service?: FakeChatAgentsService) {
  const provide = service ? { [chatAgentsServiceKey as symbol]: service } : {}
  const wrapper = mount(SeveralAgentsSection, {
    global: { plugins: [createTranslations()], provide },
  })
  await flushPromises()
  const box = () => wrapper.get<HTMLInputElement>('[name=several-agents]')
  const choose = async (isOn: boolean) => {
    await box().setValue(isOn)
    await flushPromises()
  }
  return { wrapper, box, choose }
}

test('turns the experiment on and off', async () => {
  const service = new FakeChatAgentsService(new FakeChatService(), [chatAgent(1)], false)
  const { wrapper, box, choose } = await mountSetting(service)
  expect(wrapper.text()).toContain('Experimental')
  expect(box().element.checked).toBe(false)
  await choose(true)
  expect(box().element.checked).toBe(true)
  await choose(false)
  expect(service.calls).toEqual(['setSeveral true', 'setSeveral false'])
})

test('keeps opening agents to the user, once there can be several', async () => {
  const service = new FakeChatAgentsService(new FakeChatService(), [chatAgent(1)], false)
  const { wrapper, choose } = await mountSetting(service)
  expect(wrapper.find('[name=agents-opening]').exists()).toBe(false)
  await choose(true)
  const opening = wrapper.get<HTMLInputElement>('[name=agents-opening]')
  expect(opening.element.checked).toBe(true)
  await opening.setValue(false)
  await flushPromises()
  expect(opening.element.checked).toBe(false)
  expect(service.calls).toEqual(['setSeveral true', 'setOpening false'])
})

test('says what turning it off does to the other agents', async () => {
  const agents = [chatAgent(1), chatAgent(2)]
  const { wrapper } = await mountSetting(new FakeChatAgentsService(new FakeChatService(), agents))
  expect(wrapper.text()).toContain('closes every agent but the one in front')
})

test('stays as it was when the choice is not saved', async () => {
  const service = new FakeChatAgentsService(new FakeChatService(), [chatAgent(1)], false)
  service.error = new Error('no', { cause: { code: 'chat.storage', detail: 'disk full' } })
  const { wrapper, box, choose } = await mountSetting(service)
  await choose(true)
  expect(box().element.checked).toBe(false)
  expect(wrapper.get('[role=alert]').text()).toContain('disk full')
})

test('chooses whether the chat comes back, which it does at first', async () => {
  const service = new FakeChatAgentsService(new FakeChatService())
  const { wrapper } = await mountSetting(service)
  const box = () => wrapper.get<HTMLInputElement>('[name=reopen-chat]')
  expect(box().element.checked).toBe(true)
  await box().setValue(false)
  await flushPromises()
  expect(box().element.checked).toBe(false)
  service.error = new Error('no', { cause: { code: 'chat.storage', detail: 'disk full' } })
  await box().setValue(true)
  await flushPromises()
  expect(box().element.checked).toBe(false)
  expect(wrapper.get('[role=alert]').text()).toContain('disk full')
})

test('shows nothing in a window without the service', async () => {
  expect((await mountSetting()).wrapper.text()).toBe('')
})

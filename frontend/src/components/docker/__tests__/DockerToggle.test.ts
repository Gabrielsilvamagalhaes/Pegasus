import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeDockerService } from '../../../services/docker/__tests__/FakeDockerService'
import { dockerServiceKey } from '../../../services/docker/dockerService'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import DockerToggle from '../DockerToggle.vue'

beforeEach(() => setActivePinia(createPinia()))

test('opens the panel in the place of the chat', async () => {
  const chat = useChatPanelStore()
  chat.show()
  const provide = { [dockerServiceKey as symbol]: new FakeDockerService() }
  const wrapper = mount(DockerToggle, { global: { plugins: [createTranslations()], provide } })
  const button = wrapper.get('[name=toggle-docker]')
  await button.trigger('click')
  expect([button.attributes('aria-expanded'), chat.isOpen]).toEqual(['true', false])
  await button.trigger('click')
  expect(button.attributes('aria-expanded')).toBe('false')
})

test('is not there without the service', () => {
  const wrapper = mount(DockerToggle, { global: { plugins: [createTranslations()] } })
  expect(wrapper.find('button').exists()).toBe(false)
})

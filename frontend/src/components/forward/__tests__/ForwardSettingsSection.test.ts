import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeForwardService } from '../../../services/forward/__tests__/FakeForwardService'
import { forwardServiceKey } from '../../../services/forward/forwardService'
import ForwardSettingsSection from '../ForwardSettingsSection.vue'

const host = { id: 'h', name: 'web', address: 'web', port: 22, user: 'me', tags: [] }

async function mountSection(provide: Record<symbol, FakeForwardService>) {
  const global = { plugins: [createPinia(), createTranslations()], provide }
  const wrapper = mount(ForwardSettingsSection, { props: { host }, global })
  await flushPromises()
  return wrapper
}

test('shows the forwards only when the service is provided', async () => {
  const provided = await mountSection({ [forwardServiceKey as symbol]: new FakeForwardService() })
  expect(provided.text()).toContain('Local port forwards')
  expect((await mountSection({})).text()).toBe('')
})

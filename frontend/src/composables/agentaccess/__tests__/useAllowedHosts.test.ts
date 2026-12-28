import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeAgentAccessService } from '../../../services/agentaccess/__tests__/FakeAgentAccessService'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useAllowedHosts } from '../useAllowedHosts'

beforeEach(() => setActivePinia(createPinia()))

async function readAllowed(service: FakeAgentAccessService) {
  await useHostStore().load(new FakeHostService(savedHosts()))
  const allowed = effectScope().run(() => useAllowedHosts(service))
  if (!allowed) throw new Error('scope returned nothing; expected the allowed hosts')
  await flushPromises()
  return () => [...allowed.value]
}

test('names the hosts the agent may work on', async () => {
  expect((await readAllowed(new FakeAgentAccessService(['b'])))()).toEqual(['b'])
})

test('reads them again when the editor closes, which saved the switch', async () => {
  const service = new FakeAgentAccessService()
  const allowed = await readAllowed(service)
  useHostStore().openEditor(null)
  await flushPromises()
  await service.setAllowed('a', true)
  useHostStore().closeEditor()
  await flushPromises()
  expect(allowed()).toEqual(['a'])
})

test('marks no host while the switches cannot be read', async () => {
  const service = new FakeAgentAccessService(['b'])
  service.error = new Error('disk full')
  expect((await readAllowed(service))()).toEqual([])
})

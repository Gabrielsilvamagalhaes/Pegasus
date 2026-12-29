import { expect, test } from 'vitest'
import { createWailsPolicyService, type PolicyBindings } from '../wailsPolicyService'

type PolicyMessage = Parameters<PolicyBindings['SetHostPolicy']>[1]

class FakePolicyBindings implements PolicyBindings {
  stored: PolicyMessage = { level: 'allowlist', allowlist: null }

  async HostPolicy() {
    return { ...this.stored }
  }

  async SetHostPolicy(_id: string, chosen: PolicyMessage) {
    this.stored = chosen
    return this.HostPolicy()
  }

  async DefaultAllowlist(): Promise<string[] | null> {
    return null
  }
}

test('reads and writes the policy of a host', async () => {
  const service = createWailsPolicyService(new FakePolicyBindings())
  expect(await service.read('root')).toEqual({
    level: 'allowlist',
    allowlist: [],
  })
  const saved = await service.save('a', { level: 'automatic', allowlist: ['ls'] })
  expect(saved).toEqual({ level: 'automatic', allowlist: ['ls'] })
  expect(await service.defaultAllowlist()).toEqual([])
})

test('refuses a level it does not know', async () => {
  const bindings = new FakePolicyBindings()
  bindings.stored = { level: 'sometimes', allowlist: [] }
  await expect(createWailsPolicyService(bindings).read('a')).rejects.toThrow(
    'invalid policy level: sometimes; expected approve_all, allowlist, automatic',
  )
})

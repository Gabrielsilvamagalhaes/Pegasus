import { expect, test } from 'vitest'
import type { HostDetails } from '../../../types/hosts/host'
import { type BoundHost, createWailsHostService, type HostBindings } from '../wailsHostService'

class FakeHostBindings implements HostBindings {
  readonly calls: string[] = []
  listed: BoundHost[] | null = null

  async ListHosts(): Promise<BoundHost[] | null> {
    return this.listed
  }

  async CreateHost(details: HostDetails): Promise<BoundHost> {
    return { ...details, id: 'new', tags: null }
  }

  async UpdateHost(id: string, details: HostDetails): Promise<BoundHost> {
    return { ...details, id }
  }

  async DeleteHost(id: string): Promise<void> {
    this.calls.push(id)
  }
}

test('turns the null lists of Go into empty ones', async () => {
  const bindings = new FakeHostBindings()
  const service = createWailsHostService(bindings)
  const details = { name: 'a', address: 'b', port: 22, user: 'c', tags: ['x'] }
  expect(await service.list()).toEqual([])
  bindings.listed = [{ ...details, id: 'a', tags: null }]
  expect((await service.list())[0]?.tags).toEqual([])
  expect((await service.create(details)).tags).toEqual([])
  expect(await service.update('a', details)).toEqual({ ...details, id: 'a' })
  await service.delete('a')
  expect(bindings.calls).toEqual(['a'])
})

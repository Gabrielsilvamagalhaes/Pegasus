import { expect, test } from 'vitest'
import { passwordAuthentication } from '../../../types/keyauth/authentication'
import {
  type BoundImportableHost,
  createWailsHostImportService,
  type HostImportBindings,
} from '../wailsHostImportService'
import { importableHosts } from './importableFixtures'

class FakeHostImportBindings implements HostImportBindings {
  hosts: BoundImportableHost[] | null = null
  imported: object[] | null = []

  async ListImportableHosts() {
    return { path: '/config', hosts: this.hosts }
  }

  async ImportHosts(picked: object[] | null): Promise<null> {
    this.imported = picked
    return null
  }
}

test('turns the nulls of Go into empty values', async () => {
  const bindings = new FakeHostImportBindings()
  const service = createWailsHostImportService(bindings)
  expect(await service.read()).toEqual({ path: '/config', hosts: [] })
  const [web] = importableHosts()
  if (!web) throw new Error('missing fixture: expected a first importable host')
  const problem = { code: 'hosts.invalid_port', detail: 'x', params: null }
  bindings.hosts = [{ ...web, tags: null, problem }]
  expect((await service.read()).hosts).toEqual([{ ...web, problem: { ...problem, params: {} } }])
})

test('sends only what a host is saved with', async () => {
  const bindings = new FakeHostImportBindings()
  await createWailsHostImportService(bindings).save(importableHosts().slice(0, 1))
  expect(bindings.imported).toEqual([
    {
      name: 'web',
      address: 'web.example.com',
      port: 22,
      user: 'ana',
      tags: [],
      authentication: { ...passwordAuthentication, method: 'key', keyPath: '~/.ssh/web' },
    },
  ])
})

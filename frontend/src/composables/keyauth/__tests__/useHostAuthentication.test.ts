import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeKeyAuthService } from '../../../services/keyauth/__tests__/FakeKeyAuthService'
import type { Host } from '../../../types/hosts/host'
import { passwordAuthentication } from '../../../types/keyauth/authentication'
import type {
  HostFormSectionContext,
  HostLoginPart,
  HostSaveCheck,
  HostSavedHook,
} from '../../hosts/useHostForm'
import { useHostAuthentication } from '../useHostAuthentication'

const host: Host = { id: 'h1', name: 'web-1', address: 'a', port: 22, user: 'u', tags: [] }

class FakeHostForm implements HostFormSectionContext {
  readonly hooks: HostSavedHook[] = []

  readonly checks: HostSaveCheck[] = []

  beforeSave(check: HostSaveCheck): void {
    this.checks.push(check)
  }

  onSaved(hook: HostSavedHook): void {
    this.hooks.push(hook)
  }

  readonly login: HostLoginPart[] = []

  describeLogin(part: HostLoginPart): void {
    this.login.push(part)
  }

  noteChange(): void {}

  async save(): Promise<void> {
    for (const check of this.checks) check()
    for (const hook of this.hooks) await hook(host)
  }
}

test('shows the saved value and writes only a change', async () => {
  const service = new FakeKeyAuthService([
    ['h1', { ...passwordAuthentication, method: 'key', keyPath: '/keys/id' }],
  ])
  const form = new FakeHostForm()
  const fields = useHostAuthentication(service, form, 'h1')
  await flushPromises()
  expect([fields.method.value, fields.keyPath.value]).toEqual(['key', '/keys/id'])
  await form.save()
  expect(service.writes).toEqual([])
  fields.method.value = 'password'
  await form.save()
  expect(service.writes).toEqual([{ id: 'h1', ...passwordAuthentication }])
})

test('saves the key path of a new host', async () => {
  const service = new FakeKeyAuthService()
  const form = new FakeHostForm()
  const fields = useHostAuthentication(service, form, null)
  fields.method.value = 'key'
  fields.keyPath.value = ' ~/.ssh/id '
  const authentication = { ...passwordAuthentication, method: 'key', keyPath: '~/.ssh/id' }
  expect(form.login.map((part) => part())).toEqual([{ authentication }])
  await form.save()
  expect(service.writes).toEqual([{ id: 'h1', ...authentication }])
})

test('saves a chosen key of ssh-agent, and shows it again', async () => {
  const service = new FakeKeyAuthService([
    ['h1', { ...passwordAuthentication, method: 'key', keyPath: '/keys/id' }],
  ])
  const form = new FakeHostForm()
  const fields = useHostAuthentication(service, form, 'h1')
  await flushPromises()
  fields.method.value = 'ssh-agent'
  await form.save()
  fields.heldKey.value = { fingerprint: 'SHA256:a', name: 'ana@laptop' }
  await form.save()
  const held = { ...passwordAuthentication, method: 'ssh-agent' }
  const chosen = { ...held, agentKey: 'SHA256:a', agentKeyName: 'ana@laptop' }
  expect(service.writes).toEqual([
    { id: 'h1', ...held },
    { id: 'h1', ...chosen },
  ])
  const again = useHostAuthentication(service, new FakeHostForm(), 'h1')
  await flushPromises()
  expect(again.heldKey.value).toEqual({ fingerprint: 'SHA256:a', name: 'ana@laptop' })
})

test('leaves the value alone when it could not be read', async () => {
  const service = new FakeKeyAuthService()
  service.error = new Error('boom')
  const form = new FakeHostForm()
  const fields = useHostAuthentication(service, form, 'h1')
  await flushPromises()
  expect(fields.failure.value?.detail).toBe('boom')
  // A test of the connection would try another login than the saved one.
  expect(() => form.login[0]?.()).toThrow()
  service.error = null
  fields.method.value = 'key'
  await form.save()
  expect(service.writes).toEqual([])
})

import { expect, test } from 'vitest'
import type { CredentialNotSaved, CredentialQuestion } from '../../../types/credentials/credential'
import {
  type BackendQuestion,
  type CredentialEventPayloads,
  type CredentialEventSource,
  createWailsCredentialService,
  type VaultBindings,
} from '../wailsCredentialService'
import { questionFixture } from './FakeCredentialService'

class FakeVaultBindings implements VaultBindings {
  readonly calls: unknown[][] = []
  waiting: BackendQuestion[] | null = null

  async ListCredentialQuestions() {
    return this.waiting
  }

  async AnswerCredential(reply: { questionId: string; secret: string; save: boolean }) {
    this.calls.push(['answer', reply])
  }

  async DismissCredential(id: string) {
    this.calls.push(['dismiss', id])
  }

  async HasPassword(id: string) {
    this.calls.push(['has', id])
    return true
  }

  async SavePassword(id: string, password: string) {
    this.calls.push(['save', id, password])
  }

  async ForgetPassword(id: string) {
    this.calls.push(['forget', id])
  }
}

class FakeCredentialEvents implements CredentialEventSource {
  private listeners = new Map<string, (event: { data: never }) => void>()

  On<Name extends keyof CredentialEventPayloads>(
    name: Name,
    listener: (event: { data: CredentialEventPayloads[Name] }) => void,
  ): () => void {
    this.listeners.set(name, listener)
    return () => this.listeners.delete(name)
  }

  emit<Name extends keyof CredentialEventPayloads>(
    name: Name,
    data: CredentialEventPayloads[Name],
  ): void {
    this.listeners.get(name)?.({ data: data as never })
  }
}

function connected() {
  const vault = new FakeVaultBindings()
  const events = new FakeCredentialEvents()
  const savedHosts = {
    OpenSavedHost: async (id: string) => `session of ${id}`,
    ReopenSavedHost: async (id: string, _size: unknown, ended: string) => `${id} after ${ended}`,
  }
  return { vault, events, service: createWailsCredentialService(vault, savedHosts, events) }
}

test('passes each call to its binding', async () => {
  const { vault, service } = connected()
  expect(await service.openHost('a', { columns: 80, rows: 24 })).toBe('session of a')
  expect(await service.reopenHost('a', { columns: 80, rows: 24 }, 's1')).toBe('a after s1')
  expect(await service.listQuestions()).toEqual([])
  expect(await service.hasPassword('a')).toBe(true)
  await service.answer('q1', 's3cret', true)
  await service.dismiss('q1')
  await service.savePassword('a', 's3cret')
  await service.forgetPassword('a')
  expect(vault.calls).toEqual([
    ['has', 'a'],
    ['answer', { questionId: 'q1', secret: 's3cret', save: true }],
    ['dismiss', 'q1'],
    ['save', 'a', 's3cret'],
    ['forget', 'a'],
  ])
})

test('turns events into what the screen knows', () => {
  const { events, service } = connected()
  const asked: CredentialQuestion[] = []
  const settled: string[] = []
  const notSaved: CredentialNotSaved[] = []
  service.onAsked((question) => asked.push(question))
  service.onSettled((id) => settled.push(id))
  service.onNotSaved((told) => notSaved.push(told))
  events.emit('credentials:asked', { ...questionFixture(), opener: 'agent', reason: 'new one' })
  events.emit('credentials:settled', { questionId: 'q1' })
  const code = 'credentials.keyring_locked'
  events.emit('credentials:not-saved', {
    hostId: 'a',
    label: 'db-1',
    kind: 'password',
    code,
    detail: 'no',
    params: null,
  })
  expect(asked).toEqual([questionFixture({ opener: 'agent' })])
  expect(settled).toEqual(['q1'])
  expect(notSaved).toEqual([
    { hostId: 'a', label: 'db-1', kind: 'password', failure: { code, detail: 'no', params: {} } },
  ])
})

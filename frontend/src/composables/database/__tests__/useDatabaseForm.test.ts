import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { FakeDatabaseService } from '../../../services/database/__tests__/FakeDatabaseService'
import { useDatabaseStore } from '../../../stores/database/useDatabaseStore'
import type { DatabaseConnection } from '../../../types/database/connection'
import { useDatabaseForm } from '../useDatabaseForm'
import { inDatabases, openedDatabase } from './openedDatabase'

function openedForm(
  saved: DatabaseConnection | null,
  service = new FakeDatabaseService(saved ? [saved] : []),
) {
  const told = { closed: 0 }
  const { made: form } = inDatabases(service, () =>
    useDatabaseForm({
      service,
      connection: saved,
      password: () => 'typed',
      close: () => {
        told.closed++
      },
    }),
  )
  return { form, service, told }
}

describe('useDatabaseForm', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('starts a new connection through a server, read only', () => {
    const { fields } = openedForm(null).form

    expect(fields).toMatchObject({ reach: 'server', address: '127.0.0.1', port: '3306' })
    expect(fields).toMatchObject({ readOnly: true, remembers: true })
  })

  it('saves without the password and connects with it', async () => {
    const { form, service, told } = openedForm(null)
    Object.assign(form.fields, { name: 'logs', port: ' 3307 ' })

    await form.submit()
    await flushPromises()

    expect(JSON.stringify(service.given('save'))).not.toContain('typed')
    expect(service.given('save')[0]?.[1]).toMatchObject({ name: 'logs', port: 3307 })
    expect(service.given('connect')).toEqual([['new-logs', 'typed', true]])
    expect(told.closed).toBe(1)
  })

  it('names a port that is no number, and sends nothing', async () => {
    const { form, service } = openedForm(null)
    form.fields.port = '33o6'

    await form.submit()

    expect(form.failure.value).toMatchObject({
      code: 'database.invalid_port',
      params: { value: '33o6' },
    })
    expect(service.given('save')).toHaveLength(0)
  })

  it('tells what answered a test until something else is typed', async () => {
    const { form } = openedForm(connection())

    await form.test()
    expect(form.tested.value?.version).toBe('8.4.3')
    form.forgetTest()

    expect(form.tested.value).toBeNull()
  })

  it('keeps why a test failed, and is ready for the next', async () => {
    const { form, service } = openedForm(connection())
    service.errors.test = databaseError('unreachable')

    await form.test()

    expect(form.failure.value?.code).toBe('database.unreachable')
    expect(form.isBusy.value).toBe('')
  })

  it('deletes the connection and what is open of it', async () => {
    const { service, store } = await openedDatabase([connection()])
    const { form, told } = openedForm(connection(), service)

    await form.remove()

    expect(service.given('delete')).toEqual([['c-1']])
    expect(store.connections).toHaveLength(0)
    expect(store.links).toEqual({})
    expect(told.closed).toBe(1)
  })

  it('drops the open tables once the connection leads to another server', async () => {
    const { link, openOrders, service } = await openedDatabase([connection()])
    await openOrders()
    const { form } = openedForm(connection(), service)
    form.fields.name = 'renamed'
    await form.submit()
    expect(link.documents).toHaveLength(1)

    form.fields.address = 'other.example.com'
    await form.submit()

    expect(useDatabaseStore().linkOf('c-1').documents).toHaveLength(0)
  })
})

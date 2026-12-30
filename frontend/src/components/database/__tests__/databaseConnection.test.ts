import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { mountDatabases } from './mountDatabases'

describe('a database connection', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('invites to add the first one', async () => {
    const { wrapper } = await mountDatabases()

    expect(wrapper.text()).toContain('No saved database yet.')
  })

  it('opens with one click and shows its tables', async () => {
    const { wrapper, click } = await mountDatabases([connection()])

    await click('open-connection')

    const names = wrapper.findAll('[name=open-table]').map((table) => table.text())
    expect(names).toEqual(['customers2', 'orders3', 'paidview'])
    expect(wrapper.get('footer').text()).toContain('MySQL 8.4')
  })

  it('filters the tables by name', async () => {
    const { wrapper, click } = await mountDatabases([connection()])
    await click('open-connection')

    await wrapper.get('[name=filter-tables]').setValue('ORD')
    expect(wrapper.findAll('[name=open-table]')).toHaveLength(1)
    await wrapper.get('[name=filter-tables]').setValue('nothing')

    expect(wrapper.text()).toContain('No table matches.')
  })

  it('asks for a password that is not saved, and connects with it', async () => {
    const { wrapper, service, click } = await mountDatabases([connection()])
    service.errors.connect = databaseError('password_needed')
    await click('open-connection')
    expect(wrapper.text()).toContain('The password of this connection is not saved.')
    delete service.errors.connect

    await wrapper.get('[name=database-password]').setValue('typed')
    await wrapper.get('.state form').trigger('submit')
    await flushPromises()

    expect(service.given('connect').at(-1)).toEqual(['c-1', 'typed', true])
    expect(wrapper.find('.state').exists()).toBe(false)
  })

  it('offers another password when MySQL refuses the saved one', async () => {
    const { wrapper, service, click, has } = await mountDatabases([connection()])
    service.errors.connect = databaseError('login_refused', { message: 'Access denied' })
    await click('open-connection')
    expect(wrapper.get('[role=alert]').text()).toContain('may be old')

    await click('enter-password')

    expect(has('send-password')).toBe(true)
  })

  it('gives up an attempt that takes too long', async () => {
    const { wrapper, service, click, has } = await mountDatabases([connection()])
    service.hold('connect')
    await click('open-connection')
    expect(wrapper.text()).toContain('Connecting to storefront…')

    await click('cancel-connection')

    expect(has('cancel-connection')).toBe(false)
    expect(service.given('disconnect')).toEqual([['c-1']])
  })

  it('keeps the rows of a lost connection, and connects again', async () => {
    const { wrapper, service, click, openOrders } = await mountDatabases([connection()])
    await openOrders()

    service.end('c-1')
    await flushPromises()
    expect(wrapper.text()).toContain('The connection to db.example.com was lost')
    expect(wrapper.findAll('tr.values')).toHaveLength(3)
    await click('connect-again')

    expect(wrapper.text()).not.toContain('was lost')
  })

  it('says it when the user may see no database', async () => {
    const { wrapper, service, click } = await mountDatabases([connection()])
    service.opened = { ...service.opened, databases: [] }

    await click('open-connection')

    expect(wrapper.text()).toContain('This user sees no database')
  })

  it('switches read only from the footer', async () => {
    const { service, click, openOrders, has } = await mountDatabases([connection()])
    await openOrders()
    expect(has('add-row')).toBe(true)

    await click('read-only')

    expect(service.given('setReadOnly')).toEqual([['c-1', true]])
    expect(has('add-row')).toBe(false)
  })
})

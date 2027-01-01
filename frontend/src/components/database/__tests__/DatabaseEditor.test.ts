import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { chooseOption } from '../../dropdown/__tests__/dropdownInTests'
import { mountDatabases } from './mountDatabases'

describe('the form of a database connection', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('saves a direct connection and opens it', async () => {
    const { wrapper, service, click, has } = await mountDatabases()
    await click('add-database')
    await click('reach-direct')
    await wrapper.get('[name=database-name]').setValue('logs')
    await wrapper.get('[name=database-address]').setValue('db.example.com')
    await wrapper.get('[name=database-user]').setValue('app')
    await wrapper.get('.editor [name=database-password]').setValue('typed')

    await wrapper.get('.editor form').trigger('submit')
    await flushPromises()

    expect(service.given('save')[0]?.[1]).toMatchObject({ reach: 'direct', user: 'app' })
    expect(service.given('connect')).toEqual([['new-logs', 'typed', true]])
    expect(has('database-name')).toBe(false)
    expect(wrapper.get('[data-connection=new-logs]').text()).toContain('logs')
  })

  it('swaps the address of the server for none when the reach changes', async () => {
    const { wrapper, click } = await mountDatabases()
    await click('add-database')
    const address = () => wrapper.get<HTMLInputElement>('[name=database-address]').element.value
    expect(address()).toBe('127.0.0.1')

    await click('reach-direct')
    expect(address()).toBe('')
    await click('reach-server')

    expect(address()).toBe('127.0.0.1')
  })

  it('lets agents read a connection through a server by the mode of that server', async () => {
    useHostStore().hosts = savedHosts()
    const through = connection({ reach: 'server', hostId: 'b', agentAllowed: true })
    const { wrapper, service, click, has } = await mountDatabases([through])
    expect(wrapper.find('[title="Agent allowed"]').exists()).toBe(true)
    await click('edit-connection')

    expect(has('agent-reads-freely')).toBe(false)
    expect(wrapper.get('[data-field=agent-hint]').text()).toContain(
      'It asks you before each query, unless web-1 is in auto mode.',
    )
    await wrapper.get('[name=allow-agent]').setValue(false)
    await wrapper.get('.editor form').trigger('submit')
    await flushPromises()
    expect(service.given('save')[0]?.[1]).toMatchObject({ agentAllowed: false })
    expect(wrapper.find('[title="Agent allowed"]').exists()).toBe(false)
  })

  it('has a switch of its own for a direct connection that agents read freely', async () => {
    const { wrapper, service, click, has } = await mountDatabases([connection()])
    await click('edit-connection')
    const hint = () => wrapper.get('[data-field=agent-hint]').text()
    expect(has('agent-reads-freely')).toBe(false)

    await wrapper.get('[name=allow-agent]').setValue(true)
    expect(hint()).toContain('It asks you before each query.')
    await wrapper.get('[name=agent-reads-freely]').setValue(true)

    expect(hint()).not.toContain('asks')
    await wrapper.get('.editor form').trigger('submit')
    await flushPromises()
    const saved = { agentAllowed: true, agentReadsFreely: true }
    expect(service.given('save')[0]?.[1]).toMatchObject(saved)
  })

  it('takes the saved password when none is typed, and tells what answered', async () => {
    const { wrapper, service, click } = await mountDatabases([connection()])
    await click('edit-connection')

    await click('test-database')

    expect(service.given('test')[0]?.[2]).toBeNull()
    expect(wrapper.get('.tested').text()).toBe('Connected. MySQL 8.4.3, user app.')
  })

  it('sends an empty password where none is saved', async () => {
    const { service, click } = await mountDatabases([connection({ hasPassword: false })])
    await click('edit-connection')

    await click('test-database')

    expect(service.given('test')[0]?.[2]).toBe('')
  })

  it('stays open and says why it could not save', async () => {
    const { wrapper, service, click } = await mountDatabases([connection()])
    service.errors.save = databaseError('invalid_user', { value: '' })
    await click('edit-connection')

    await wrapper.get('.editor form').trigger('submit')
    await flushPromises()

    expect(wrapper.get('.editor [role=alert]').text()).toContain('Type the user of MySQL.')
  })

  it('counts a chosen host as a change, which the last test says nothing of', async () => {
    useHostStore().hosts = savedHosts()
    const { wrapper, service, click } = await mountDatabases([
      connection({ reach: 'server', hostId: 'a' }),
    ])
    await click('edit-connection')
    await click('test-database')
    expect(wrapper.find('.tested').exists()).toBe(true)

    await chooseOption(wrapper, 'database-host', 'web-1')

    expect(wrapper.find('.tested').exists()).toBe(false)
    await click('test-database')
    expect(service.given('test').at(-1)).toContainEqual(expect.objectContaining({ hostId: 'b' }))
  })

  it('takes a certificate of the user', async () => {
    const { wrapper, click } = await mountDatabases([connection()])
    await click('edit-connection')
    await chooseOption(wrapper, 'database-encryption', 'TLS, with a certificate of your own')

    await click('choose-certificate')

    const path = wrapper.get<HTMLInputElement>('[name=database-certificate]')
    expect(path.element.value).toBe('/home/ana/ca.pem')
  })

  it('deletes a connection once confirmed', async () => {
    const { wrapper, service, click } = await mountDatabases([connection()])
    await click('edit-connection')

    await click('delete-database')
    expect(service.given('delete')).toHaveLength(0)
    await click('confirm-delete-database')

    expect(service.given('delete')).toEqual([['c-1']])
    expect(wrapper.text()).toContain('No saved database yet.')
  })
})

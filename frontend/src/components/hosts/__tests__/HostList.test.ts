import { expect, test } from 'vitest'
import { mountHosts } from './mountHosts'

test('creates a host with port 22 and tags', async () => {
  const { hosts, wrapper, click, submit } = await mountHosts()
  await click('[name=add-host]')
  await wrapper.get('[name=host-name]').setValue('cache')
  await wrapper.get('[name=host-address]').setValue('10.0.0.3')
  await wrapper.get('[name=host-user]').setValue('ops')
  await wrapper.get('[name=host-tags]').setValue('prod, cache')
  await submit('form')
  expect(hosts.hosts.at(-1)).toMatchObject({ name: 'cache', port: 22, tags: ['prod', 'cache'] })
  expect(wrapper.find('form').exists()).toBe(false)
  expect(wrapper.html()).toContain('ops@10.0.0.3:22')
})

test('edits a host and explains a refused value', async () => {
  const { hosts, wrapper, click, submit } = await mountHosts()
  await click('[data-host=b] [name=edit]')
  await wrapper.get('[name=host-port]').setValue('ssh')
  await submit('form')
  expect(wrapper.get('[role=alert]').text()).toBe(
    'Invalid port "ssh": expected a number from 1 to 65535.',
  )
  await wrapper.get('[name=host-port]').setValue('2200')
  await submit('form')
  expect(hosts.hosts[1]).toMatchObject({ id: 'b', port: 2200 })
})

test('deletes only after a confirmation', async () => {
  const { hosts, wrapper, click } = await mountHosts()
  await click('[data-host=a] [name=delete]')
  expect(wrapper.get('[role=alertdialog]').text()).toContain('Delete db-1?')
  await click('[name=cancel-delete]')
  expect(hosts.hosts).toHaveLength(2)
  await click('[data-host=a] [name=delete]')
  await click('[name=confirm-delete]')
  expect(hosts.hosts.map((host) => host.id)).toEqual(['b'])
  expect(wrapper.find('[data-host=a]').exists()).toBe(false)
})

test('one field filters by name, address and tag', async () => {
  const { wrapper } = await mountHosts()
  const listed = () => wrapper.findAll('li strong').map((item) => item.text())
  const filter = wrapper.get('[name=host-filter]')
  await filter.setValue('db')
  expect(listed()).toEqual(['db-1'])
  await filter.setValue('10.0.0.2')
  expect(listed()).toEqual(['web-1'])
  await filter.setValue('nothing')
  expect(listed()).toEqual([])
  expect(wrapper.text()).toContain('No host matches the filter.')
})

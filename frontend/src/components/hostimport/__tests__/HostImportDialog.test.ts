import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { importableHosts } from '../../../services/hostimport/__tests__/importableFixtures'
import { mountHosts } from '../../hosts/__tests__/mountHosts'

async function openImport(hosts = importableHosts()) {
  const mounted = await mountHosts()
  mounted.imports.hosts = hosts
  await mounted.click('[name=open-import]')
  const row = (name: string) => mounted.wrapper.get(`[data-import=${name}]`)
  const box = (name: string) => row(name).get<HTMLInputElement>('input').element
  return { ...mounted, row, box }
}

test('shows each host with what stands in its way', async () => {
  const { row, box } = await openImport()
  expect(row('web').text()).toContain('ana@web.example.com:22')
  expect(row('web').text()).toContain('Key file ~/.ssh/web')
  expect(row('inner').text()).toContain('through a proxy (bastion)')
  expect(row('db').text()).toContain('Already saved as db-1.')
  expect(row('broken').text()).toContain('Invalid port "0"')
  const states = ['web', 'inner', 'db', 'broken'].map((name) => {
    const { checked, disabled } = box(name)
    return [checked, disabled]
  })
  expect(states).toEqual([
    [true, false],
    [false, false],
    [false, true],
    [false, true],
  ])
})

test('saves the picked hosts, closes and shows them in the list', async () => {
  const { imports, hosts, wrapper, row } = await openImport()
  await row('inner').get('input').trigger('change')
  expect(wrapper.get('[name=import-hosts]').text()).toBe('Import 2 hosts')
  hosts.hosts.push({ id: 'c', name: 'web', address: 'w', port: 22, user: 'ana', tags: [] })
  await wrapper.get('[name=import-hosts]').trigger('submit')
  await flushPromises()
  expect(imports.saved.map(({ name }) => name)).toEqual(['web', 'inner'])
  expect(wrapper.find('dialog[open]').exists()).toBe(false)
  expect(wrapper.find('[data-host=c]').exists()).toBe(true)
})

test('says why there is nothing to import', async () => {
  const { imports, wrapper, click } = await openImport([])
  expect(wrapper.get('dialog[open]').text()).toContain('/home/ana/.ssh/config names no host.')
  expect(wrapper.get('[name=import-hosts]').attributes()).toHaveProperty('disabled')
  await click('[name=cancel-import]')
  const cause = { code: 'hostimport.no_config', detail: '' }
  imports.error = new Error('no file', { cause })
  await click('[name=open-import]')
  expect(wrapper.get('dialog[open] [role=alert]').text()).toContain('no SSH config file')
})

import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { mountHosts } from '../../hosts/__tests__/mountHosts'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'

const server = '.connect [name=server]'

async function mountScreen() {
  const mounted = await mountHosts(undefined, HostWorkspaceLayer, true)
  const type = (text: string) => mounted.wrapper.get(server).setValue(text)
  const press = async (key: string) => {
    await mounted.wrapper.get(server).trigger('keydown', { key })
    await flushPromises()
  }
  const listed = () =>
    mounted.wrapper.findAll('.connect [role=option]').map((row) => row.attributes('data-option'))
  return { ...mounted, type, press, listed }
}

test('a word finds saved hosts, and Enter connects to the first', async () => {
  const { credentials, type, press, listed } = await mountScreen()
  expect(listed()).toEqual(['host-a', 'host-b'])
  await type('web')
  expect(listed()).toEqual(['host-b'])
  await press('Enter')
  expect(credentials.opened).toEqual(['b'])
})

test('the target of a saved host means that host, whose policy then applies', async () => {
  const { wrapper, type, listed } = await mountScreen()
  await type('deploy@10.0.0.2:2222')
  expect(listed()).toEqual(['host-b'])
  expect(wrapper.find('form.login').exists()).toBe(false)
})

test('another target asks for its password, and Enter goes to that field', async () => {
  const { wrapper, type, press, listed } = await mountScreen()
  await type('deploy@10.0.0.2')
  expect(listed()).toEqual([])
  expect(wrapper.get('form.login').text()).toContain('deploy@10.0.0.2, port 22')
  await press('Enter')
  expect(document.activeElement).toBe(wrapper.get('form.login [name=password]').element)
})

test('what is neither says how to write a server', async () => {
  const { wrapper, type } = await mountScreen()
  await type('unknown')
  expect(wrapper.text()).toContain('type user@address')
  expect(wrapper.find('form.login').exists()).toBe(false)
})

import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  FakeServerPortsService,
  serverPortsError,
} from '../../../services/serverports/__tests__/FakeServerPortsService'
import { serverPortsServiceKey } from '../../../services/serverports/serverPortsService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { FakeLinkOpener } from '../../../services/window/__tests__/FakeLinkOpener'
import { linkOpenerKey } from '../../../services/window/linkOpener'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import PortsButton from '../PortsButton.vue'

beforeEach(() => setActivePinia(createPinia()))
afterEach(() => {
  document.body.innerHTML = ''
})

const at = '127.0.0.1'
const listening = [
  { port: 3000, address: at, name: 'grafana' },
  { port: 5432, address: at, name: 'postgres' },
  { port: 9090, address: at, name: '' },
]

async function mountPorts(service = new FakeServerPortsService(listening)) {
  const tabs = useTabStore()
  tabs.adopt(new FakeTerminalService(), liveSession('s-web', { hostId: 'b', label: 'web-1' }))
  const [tab] = tabs.tabs
  if (!tab) throw new Error('missing tab; expected the one of web-1')
  const [links, clipboard] = [new FakeLinkOpener(), new FakeTerminalClipboard()]
  const wrapper = mount(PortsButton, {
    attachTo: document.body,
    props: { tab },
    global: {
      plugins: [createTranslations()],
      provide: {
        [serverPortsServiceKey as symbol]: service,
        [linkOpenerKey as symbol]: links,
        [terminalClipboardKey as symbol]: clipboard,
      },
    },
  })
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  await flushPromises()
  return { wrapper, service, links, clipboard, click, tab }
}

const button = '[name=server-ports]'
const rows = '[data-listening-port]'

test('lists what listens, and asks the server only once it is looked at', async () => {
  const { wrapper, click } = await mountPorts()
  expect(wrapper.find('[role=dialog]').exists()).toBe(false)
  await click(button)
  expect(wrapper.get('[role=dialog]').attributes('aria-label')).toBe('Ports of web-1')
  expect(wrapper.findAll(rows).map((row) => row.text())).toEqual([
    '3000grafanaOpen',
    '5432postgresOpen',
    '9090A program of another userOpen',
  ])
  expect(wrapper.get(button).attributes('aria-label')).toBe('Ports of this server')
})

test('opens a port, shows where it is, copies the address and closes it', async () => {
  const { wrapper, service, links, clipboard, click } = await mountPorts()
  service.localPorts[3000] = 3001
  await click(button)
  await click('[data-listening-port="3000"] [name=open-port]')
  expect(links.opened).toEqual(['http://localhost:3001'])
  expect(wrapper.findAll(rows)).toHaveLength(2)
  expect(wrapper.get('[data-open-port]').text()).toContain(
    '3000 is in use on this computer, so it is 3001 here.',
  )
  expect(wrapper.get(button).text()).toBe('Ports 1')
  expect(wrapper.get(button).attributes('aria-label')).toContain('1 open on this computer')
  await click('[name=copy-port-address]')
  expect(clipboard.text).toBe('localhost:3001')
  await click('[name=open-port-page]')
  expect(links.opened).toHaveLength(2)
  await click('[name=close-port]')
  expect(wrapper.find('[data-open-port]').exists()).toBe(false)
  expect(wrapper.findAll(rows)).toHaveLength(3)
})

test('a port that is not a web page has an address and no link', async () => {
  const { wrapper, service, links, click } = await mountPorts()
  service.schemes[5432] = ''
  await click(button)
  await click('[data-listening-port="5432"] [name=open-port]')
  expect(wrapper.get('[data-open-port]').text()).toContain('localhost:5432')
  expect(wrapper.get('[data-open-port]').text()).toContain('This is not a web page')
  expect(wrapper.find('[name=open-port-page]').exists()).toBe(false)
  expect(links.opened).toEqual([])
})

test('takes a typed number, and says what a port is', async () => {
  const { wrapper, service, click } = await mountPorts()
  await click(button)
  await wrapper.get('[name=port-number]').setValue('70000')
  await wrapper.get('form').trigger('submit')
  expect(wrapper.get('form [role=alert]').text()).toBe('Use a number from 1 to 65535.')
  await wrapper.get('[name=port-number]').setValue('4000')
  expect(wrapper.find('form [role=alert]').exists()).toBe(false)
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(service.asked).toEqual([['s-web', { port: 4000, address: at, name: '' }]])
  expect(wrapper.get('[data-open-port]').text()).toContain('Port4000')
})

test('says why a port did not open, until it is dismissed', async () => {
  const { wrapper, service, click } = await mountPorts()
  await click(button)
  service.error = serverPortsError('forbidden', 3000)
  await click('[data-listening-port="3000"] [name=open-port]')
  expect(wrapper.get('[role=alert]').text()).toContain('This server does not allow tunnels.')
  expect(wrapper.get('[role=alert]').text()).toContain('AllowTcpForwarding')
  await click('[role=alert] button')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
})

test('a server that does not tell its ports still takes a number', async () => {
  const service = new FakeServerPortsService()
  service.error = serverPortsError('unreadable')
  const { wrapper, click } = await mountPorts(service)
  await click(button)
  expect(wrapper.get('[role=alert]').text()).toContain('did not tell which ports it has')
  expect(wrapper.find('[name=port-number]').exists()).toBe(true)
  service.error = null
  await click('[name=refresh-ports]')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  expect(wrapper.text()).toContain('Nothing else listens on this server.')
})

test('Escape closes the list and gives the focus back, and a press beside it closes it', async () => {
  const before = document.body.appendChild(document.createElement('input'))
  const { wrapper, click } = await mountPorts()
  before.focus()
  await click(button)
  expect(document.activeElement).toBe(wrapper.get('[role=dialog]').element)
  await wrapper.get('[role=dialog]').trigger('keydown', { key: 'Escape' })
  expect(wrapper.find('[role=dialog]').exists()).toBe(false)
  expect(document.activeElement).toBe(before)
  await click(button)
  before.dispatchEvent(new window.Event('pointerdown', { bubbles: true }))
  await flushPromises()
  expect(wrapper.find('[role=dialog]').exists()).toBe(false)
})

test('a server without a name goes by its address', async () => {
  const { wrapper, tab, click } = await mountPorts()
  await wrapper.setProps({ tab: { ...tab, label: '', address: '10.0.4.12' } })
  await click(button)
  expect(wrapper.get('h2').text()).toBe('Ports of 10.0.4.12')
})

test('a tab that ended has no ports', async () => {
  const { wrapper, tab } = await mountPorts()
  await wrapper.setProps({ tab: { ...tab, endReason: 'closed' } })
  expect(wrapper.find(button).exists()).toBe(false)
})

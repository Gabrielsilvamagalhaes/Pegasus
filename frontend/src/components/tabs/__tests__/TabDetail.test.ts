import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { nextTick } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { useSessionDirectoryStore } from '../../../stores/terminal/useSessionDirectoryStore'
import type { SessionTab } from '../../../types/tabs/tab'
import SessionBar from '../../terminal/SessionBar.vue'
import TabDetail from '../TabDetail.vue'

beforeEach(() => setActivePinia(createPinia()))

const tab: SessionTab = {
  tabId: 'tab-1',
  sessionId: 's1',
  hostId: 'h1',
  label: 'web-1',
  address: '10.0.0.7',
  port: 22,
  user: 'deploy',
  opener: 'user',
  endReason: null,
}

const plugins = () => ({ global: { plugins: [createTranslations()] } })

test('says who is connected until the shell tells where it is', async () => {
  const wrapper = mount(TabDetail, { props: { tab }, ...plugins() })
  expect(wrapper.text()).toBe('deploy@10.0.0.7:22')

  useSessionDirectoryStore().note('s1', '/srv/app/current')
  await nextTick()
  expect(wrapper.text()).toBe('…/app/current')
})

test('a tab with a name of the user still says which server it is', async () => {
  const named = { ...tab, customName: 'Checkout errors' }
  const wrapper = mount(TabDetail, { props: { tab: named }, ...plugins() })
  useSessionDirectoryStore().note('s1', '/srv/app')
  await nextTick()
  expect(wrapper.text()).toBe('web-1 /srv/app')
  await wrapper.setProps({ tab: { ...named, endReason: 'connection_lost' } })
  expect(wrapper.text()).toBe('web-1 Connection lost')
})

test('says why the session ended, not where it was', () => {
  useSessionDirectoryStore().note('s1', '/srv/app')
  const wrapper = mount(TabDetail, {
    props: { tab: { ...tab, endReason: 'exited' } },
    ...plugins(),
  })
  expect(wrapper.text()).toBe('Session ended')
})

test('the bar of the session has the whole path', async () => {
  const wrapper = mount(SessionBar, { props: { tab, actions: [] }, shallow: true, ...plugins() })
  expect(wrapper.find('.directory').exists()).toBe(false)

  useSessionDirectoryStore().note('s1', '/srv/app/current')
  await nextTick()
  expect(wrapper.find('.directory').text()).toBe('/srv/app/current')
})

test('a tab of a container says what runs there and why it ended', () => {
  const program = { kind: 'docker-logs', name: 'redis' } as const
  const live = mount(TabDetail, { props: { tab: { ...tab, program } }, ...plugins() })
  expect(live.text()).toBe('Logs on web-1')
  const ended = mount(SessionBar, {
    props: { tab: { ...tab, program, endReason: 'exited' }, actions: [] },
    shallow: true,
    ...plugins(),
  })
  expect(ended.text()).toContain('redis')
  expect(ended.get('.ended').text()).toBe('The logs ended.')
})

test('a tab with the log of a service says so in its own words', () => {
  const program = { kind: 'service-logs', name: 'nginx' } as const
  const live = mount(TabDetail, { props: { tab: { ...tab, program } }, ...plugins() })
  expect(live.text()).toBe('Logs on web-1')
  const ended = mount(SessionBar, {
    props: { tab: { ...tab, program, endReason: 'exited' }, actions: [] },
    shallow: true,
    ...plugins(),
  })
  expect(ended.get('.program').attributes('title')).toBe('The service in this tab')
  expect(ended.get('.ended').text()).toBe('The logs ended.')
})

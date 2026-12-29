import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeCommandHistoryService } from '../../../services/commandhistory/__tests__/FakeCommandHistoryService'
import { commandHistoryServiceKey } from '../../../services/commandhistory/commandHistoryService'
import { hostSettingsSections } from '../../hosts/hostSettingsSections'
import CommandHistorySection from '../CommandHistorySection.vue'

const host = { id: 'a', name: 'web', address: 'web', port: 22, user: 'deploy', tags: [] }

async function mountSection(service: FakeCommandHistoryService | null) {
  const wrapper = mount(CommandHistorySection, {
    props: { host },
    global: {
      plugins: [createTranslations(), createPinia()],
      provide: { [commandHistoryServiceKey as symbol]: service },
    },
  })
  await flushPromises()
  return wrapper
}

type Section = Awaited<ReturnType<typeof mountSection>>

const commandsIn = (wrapper: Section, list: 'added' | 'ran') =>
  wrapper.findAll(`[data-list=${list}] code`).map((code) => code.text())

async function click(wrapper: Section, selector: string) {
  await wrapper.get(selector).trigger('click')
  await flushPromises()
}

function failWith(service: FakeCommandHistoryService, code: string) {
  service.error = new Error('x', { cause: { code, detail: 'disk full' } })
}

test('adds a typed command, and keeps the text of one that is refused', async () => {
  const service = new FakeCommandHistoryService()
  const wrapper = await mountSection(service)
  const field = wrapper.get<HTMLInputElement>('[name=new-command]')
  await field.setValue('uptime')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect([commandsIn(wrapper, 'added'), field.element.value]).toEqual([['uptime'], ''])
  failWith(service, 'commandhistory.secret')
  await field.setValue('mysql -phunter2')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toContain('looks like it holds a password')
  expect(field.element.value).toBe('mysql -phunter2')
  await field.setValue('mysql')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
})

test('takes over, removes and forgets commands that ran', async () => {
  const service = new FakeCommandHistoryService()
  service.commands.a = ['ls', 'df -h', 'free']
  const wrapper = await mountSection(service)
  await click(wrapper, '[data-list=ran] [name=keep-command]')
  expect([commandsIn(wrapper, 'added'), commandsIn(wrapper, 'ran')]).toEqual([
    ['ls'],
    ['df -h', 'free'],
  ])
  await click(wrapper, '[aria-label="Remove df -h"]')
  expect(commandsIn(wrapper, 'ran')).toEqual(['free'])
  await click(wrapper, '[name=forget-commands]')
  expect([commandsIn(wrapper, 'added'), commandsIn(wrapper, 'ran')]).toEqual([['ls'], []])
  expect(wrapper.find('[name=forget-commands]').exists()).toBe(false)
})

test('changes a command in its row, or leaves it on Escape', async () => {
  const service = new FakeCommandHistoryService()
  service.added.a = ['ls', 'df']
  const wrapper = await mountSection(service)
  await click(wrapper, '[aria-label="Edit df"]')
  await wrapper.get('[name=edited-command]').setValue('df -h')
  await wrapper.get('[name=edited-command]').trigger('keydown', { key: 'Escape' })
  expect(commandsIn(wrapper, 'added')).toEqual(['ls', 'df'])
  await click(wrapper, '[aria-label="Edit df"]')
  await wrapper.get('[name=edited-command]').setValue('df -h')
  await wrapper.get('[data-list=added] form').trigger('submit')
  await flushPromises()
  expect(commandsIn(wrapper, 'added')).toEqual(['ls', 'df -h'])
})

test('shows the latest commands first, and all of them when asked', async () => {
  const service = new FakeCommandHistoryService()
  service.commands.a = ['1', '2', '3', '4', '5']
  const wrapper = await mountSection(service)
  expect(commandsIn(wrapper, 'ran')).toEqual(['1', '2', '3', '4'])
  await click(wrapper, '[name=show-all-commands]')
  expect(commandsIn(wrapper, 'ran')).toHaveLength(5)
})

test('explains a failure', async () => {
  const service = new FakeCommandHistoryService()
  failWith(service, 'commandhistory.storage')
  const wrapper = await mountSection(service)
  expect(wrapper.get('[role=alert]').text()).toContain('could not be read or changed: disk full')
})

test('is part of the settings of a host, and shows nothing without its service', async () => {
  expect(hostSettingsSections).toContain(CommandHistorySection)
  expect((await mountSection(null)).text()).toBe('')
})

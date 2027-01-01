import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import type { ApprovalPart, ApprovalRequest } from '../../../types/approval/approval'
import TransferApproval from '../TransferApproval.vue'

const plain = (text: string): ApprovalPart => ({ text, escaped: false })

function show(parts: ApprovalPart[]) {
  const request: ApprovalRequest = {
    id: 'r',
    kind: 'transfer',
    sessionId: 's',
    database: null,
    client: '',
    parts,
    reason: '',
    noAlways: null,
    returnsTerminal: false,
    isApproved: false,
    mayVary: false,
    hasChanges: false,
    hasScreen: false,
  }
  return mount(TransferApproval, {
    props: { request, shown: true },
    global: { plugins: [createTranslations()] },
  })
}

test('shows both paths, the size and that a file is overwritten', () => {
  const wrapper = show([plain('upload\n/home/u/a\n/srv/a\n12\noverwrite\n\nweb-1')])
  expect(wrapper.get('[data-field=direction]').text()).toContain('web-1')
  expect(wrapper.get('[data-path=from] pre').text()).toBe('/home/u/a')
  expect(wrapper.get('[data-path=to] pre').text()).toBe('/srv/a')
  expect(wrapper.get('[data-field=size]').text()).toContain('12')
  expect(wrapper.get('[data-field=destination]').classes()).toContain('overwrites')
  expect(wrapper.find('[data-path=askedRemote]').exists()).toBe(false)
  expect(wrapper.get('[data-field=host-limit]').text()).toContain('at the last moment')
})

test('shows what the agent asked for when it leads elsewhere', () => {
  const wrapper = show([
    plain('upload\n/home/u/a\n/root/.ssh/config\n12\nnew\n/srv/notes/config\nweb-1'),
  ])
  expect(wrapper.get('[data-path=to] pre').text()).toBe('/root/.ssh/config')
  expect(wrapper.get('[data-path=askedRemote] pre').text()).toBe('/srv/notes/config')
})

test('marks what would hide in a path', () => {
  const wrapper = show([
    plain('download\n/srv/'),
    { text: '\\u202e', escaped: true },
    plain('gpj\n/tmp/a\n1\nnew\n\nweb-1'),
  ])
  expect(wrapper.get('[data-path=from] mark').text()).toBe('\\u202e')
  expect(wrapper.get('[data-field=destination]').classes()).not.toContain('overwrites')
})

test('shows a request it cannot read whole', () => {
  const wrapper = show([plain('something else')])
  expect(wrapper.findAll('pre')).toHaveLength(1)
  expect(wrapper.text()).toContain('something else')
})

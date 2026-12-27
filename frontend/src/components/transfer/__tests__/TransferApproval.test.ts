import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import type { ApprovalPart } from '../../../types/approval/approval'
import TransferApproval from '../TransferApproval.vue'

const plain = (text: string): ApprovalPart => ({ text, escaped: false })

function show(parts: ApprovalPart[]) {
  const request = { id: 'r', kind: 'transfer', sessionId: 's', parts, noAlways: null }
  return mount(TransferApproval, {
    props: { request, shown: true },
    global: { plugins: [createTranslations()] },
  })
}

test('shows both paths, the size and that a file is overwritten', () => {
  const wrapper = show([plain('upload\n/home/u/a\n/srv/a\n12\noverwrite\nweb-1')])
  expect(wrapper.get('[data-field=direction]').text()).toContain('web-1')
  expect(wrapper.get('[data-path=from] pre').text()).toBe('/home/u/a')
  expect(wrapper.get('[data-path=to] pre').text()).toBe('/srv/a')
  expect(wrapper.get('[data-field=size]').text()).toContain('12')
  expect(wrapper.get('[data-field=destination]').classes()).toContain('overwrites')
})

test('marks what would hide in a path', () => {
  const wrapper = show([
    plain('download\n/srv/'),
    { text: '\\u202e', escaped: true },
    plain('gpj\n/tmp/a\n1\nnew\nweb-1'),
  ])
  expect(wrapper.get('[data-path=from] mark').text()).toBe('\\u202e')
  expect(wrapper.get('[data-field=destination]').classes()).not.toContain('overwrites')
})

test('shows a request it cannot read whole', () => {
  const wrapper = show([plain('something else')])
  expect(wrapper.findAll('pre')).toHaveLength(1)
  expect(wrapper.text()).toContain('something else')
})

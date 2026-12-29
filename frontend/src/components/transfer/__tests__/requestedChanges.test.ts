import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test } from 'vitest'
import type { Component } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { fileComparison } from '../../../services/linediff/__tests__/fileComparison'
import type { FileComparison } from '../../../types/linediff/lineDiff'
import EditApproval from '../EditApproval.vue'
import TransferApproval from '../TransferApproval.vue'

const edit = '/srv/a\n12\nexisting\n\nweb-1'
const upload = 'upload\n/home/u/a\n/srv/a\n12\noverwrite\n\nweb-1'

/** jsdom lays nothing out: a box of 100 pixels whose content has `contentHeight`. */
let contentHeight = 100
beforeEach(() => {
  contentHeight = 100
  Object.defineProperties(HTMLElement.prototype, {
    clientHeight: { configurable: true, get: () => 100 },
    scrollHeight: { configurable: true, get: () => contentHeight },
  })
})
afterEach(() => {
  Reflect.deleteProperty(HTMLElement.prototype, 'clientHeight')
  Reflect.deleteProperty(HTMLElement.prototype, 'scrollHeight')
})

function show(body: Component, text: string, changes: FileComparison | null) {
  const approvals = new FakeApprovalService()
  approvals.changes = changes
  approvals.error = new Error('the request is over')
  const wrapper = mount(body, {
    props: { request: approvalRequest(text, { hasChanges: true }), shown: true },
    global: {
      plugins: [createTranslations()],
      provide: { [approvalServiceKey as symbol]: approvals },
    },
  })
  const isRead = () => wrapper.emitted<[boolean]>('read')?.at(-1)?.[0] ?? false
  return { wrapper, isRead }
}

test.each([
  ['an edit', EditApproval, edit],
  ['an upload', TransferApproval, upload],
])('shows what %s changes, and only then counts as read', async (_, body, text) => {
  const { wrapper, isRead } = show(body, text, fileComparison())
  expect(isRead()).toBe(false)
  await flushPromises()
  expect(isRead()).toBe(true)
  expect(wrapper.get('.line.added').text()).toContain('listen 443;')
  expect(wrapper.get('.heading').text()).toMatch(/\+1\s*−1/)
})

test('an edit is read once its last line was in view', async () => {
  contentHeight = 400
  const { wrapper, isRead } = show(EditApproval, edit, fileComparison())
  await flushPromises()
  for (const pre of wrapper.findAll('pre')) {
    pre.element.scrollTop = 300
    await pre.trigger('scroll')
  }
  expect(isRead()).toBe(false)
  wrapper.get('.box').element.scrollTop = 300
  await wrapper.get('.box').trigger('scroll')
  expect(isRead()).toBe(true)
})

test('an edit whose changes cannot be read cannot be approved', async () => {
  const { wrapper, isRead } = show(EditApproval, edit, null)
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toContain('the request is over')
  expect(isRead()).toBe(false)
})

test('an edit that this version does not know is shown whole', async () => {
  const { wrapper } = show(EditApproval, 'something else', fileComparison())
  await flushPromises()
  expect(wrapper.get('pre').text()).toContain('something else')
  expect(wrapper.find('.line.added').exists()).toBe(true)
})

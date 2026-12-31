import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { fileComparison } from '../../../services/linediff/__tests__/fileComparison'
import type { FolderToCopy } from '../../../types/transfer/folder'
import FolderApproval from '../FolderApproval.vue'

const upload = 'upload\n/home/u/dist\n/srv/pub\n3\n4600\n2\nmerge\n\nweb-1'
const folder: FolderToCopy = {
  overwritten: [
    {
      name: 'index.html',
      size: 4300,
      beforeSize: 4100,
      hasLines: true,
      added: 2,
      removed: 1,
      isCompared: true,
      canUndo: true,
    },
    {
      name: 'media/tour.mp4',
      size: 3_000_000,
      beforeSize: 2_900_000,
      hasLines: false,
      added: 0,
      removed: 0,
      isCompared: false,
      canUndo: false,
    },
  ],
  created: [{ name: 'pages/cart.html', size: 2048 }],
  newFolders: ['pages'],
  unchanged: [{ name: 'robots.txt', size: 92 }],
  leftOut: [{ name: '.env', reason: 'off_limits' }],
}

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

async function show(text: string, found: FolderToCopy | null) {
  const approvals = new FakeApprovalService()
  approvals.folder = found
  approvals.changes = fileComparison()
  approvals.error = new Error('the request is over')
  const wrapper = mount(FolderApproval, {
    props: { request: approvalRequest(text, { kind: 'folder' }), shown: true },
    global: {
      plugins: [createTranslations()],
      provide: { [approvalServiceKey as symbol]: approvals },
    },
  })
  await flushPromises()
  const isRead = () => wrapper.emitted<[boolean]>('read')?.at(-1)?.[0] ?? false
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  return { wrapper, isRead, click }
}

test('shows what is overwritten first, and the changed lines of a file', async () => {
  const { wrapper, isRead, click } = await show(upload, folder)
  expect(wrapper.get('[data-field=size]').text()).toBe('3 files, 4.5 KB')
  expect(wrapper.get('[data-field=overwrites]').text()).toContain('2 files are already there')
  expect(wrapper.text()).toContain('Other files in the folder of the host stay.')
  expect(wrapper.findAll('[data-file]')).toHaveLength(2)
  expect(wrapper.get('[data-file="media/tour.mp4"]').text()).toContain('Cannot be undone')
  expect(isRead()).toBe(true)
  await click('[data-file="index.html"]')
  expect(wrapper.get('.line.added').text()).toContain('listen 443;')
  await click('[data-file="media/tour.mp4"]')
  expect(wrapper.get('.explanation').text()).toContain('cannot be compared')
})

test('lists the other files, and says why some are left out', async () => {
  const { wrapper, click } = await show(upload, folder)
  await click('[name=list-created]')
  expect(wrapper.get('[data-file="pages/cart.html"]').text()).toContain('2.0 KB')
  expect(wrapper.text()).toContain('The folder pages is created.')
  await click('[name=list-unchanged]')
  expect(wrapper.text()).toContain('The host has the same files already')
  await click('[name=list-leftOut]')
  expect(wrapper.get('[data-file=".env"]').text()).toContain('off limits to an agent')
})

test('is read once the end of the overwritten files was in view, and stays so', async () => {
  contentHeight = 400
  const { wrapper, isRead, click } = await show(upload, folder)
  for (const pre of wrapper.findAll('pre')) {
    pre.element.scrollTop = 300
    await pre.trigger('scroll')
  }
  await click('[name=list-created]')
  wrapper.get('.files').element.scrollTop = 300
  await wrapper.get('.files').trigger('scroll')
  expect(isRead()).toBe(false)
  expect(wrapper.text()).toContain('Scroll to the end of the overwritten files')
  await click('[name=list-overwritten]')
  wrapper.get('.files').element.scrollTop = 300
  await wrapper.get('.files').trigger('scroll')
  expect(isRead()).toBe(true)
  contentHeight = 900
  await click('[data-file="index.html"]')
  expect(isRead()).toBe(true)
})

test('opens on the new files when nothing is overwritten', async () => {
  const text = 'upload\n/home/u/dist\n/srv/pub\n1\n2048\n0\nnew\n\nweb-1'
  const { wrapper, isRead } = await show(text, { ...folder, overwritten: [] })
  expect(wrapper.text()).toContain('A new folder: nothing is overwritten.')
  expect(wrapper.find('[data-field=overwrites]').exists()).toBe(false)
  expect(wrapper.get('[name=list-created]').attributes('aria-pressed')).toBe('true')
  expect(isRead()).toBe(true)
})

test('says once that a download cannot be undone', async () => {
  const { wrapper } = await show(upload.replace('upload', 'download'), folder)
  expect(wrapper.get('[data-field=overwrites]').text()).toBe(
    '2 files of your computer will be overwritten. This cannot be undone.',
  )
  expect(wrapper.find('.note').exists()).toBe(false)
  expect(wrapper.get('.files').findAll('button')).toHaveLength(0)
  expect(wrapper.get('.hint').text()).toContain('they are read once you approve')
})

test.each([
  ['a folder that cannot be read', upload, null],
  ['a summary that this version does not know', 'something else', folder],
])('cannot approve %s', async (_, text, found) => {
  const { isRead } = await show(text, found)
  expect(isRead()).toBe(false)
})

import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  FakeFolderCopyService,
  folderCopy,
} from '../../../services/foldercopy/__tests__/FakeFolderCopyService'
import { useViewTabStore } from '../../../stores/tabs/useViewTabStore'
import type { FolderCopy } from '../../../types/foldercopy/folderCopy'
import FolderCopyStrips from '../FolderCopyStrips.vue'

beforeEach(() => {
  setActivePinia(createPinia())
})

async function show(over: Partial<FolderCopy>) {
  const service = new FakeFolderCopyService([
    folderCopy(over),
    folderCopy({ id: 'other', sessionId: 'db', hostName: 'db-1' }),
  ])
  const wrapper = mount(FolderCopyStrips, {
    props: { service, sessionId: 'web' },
    global: { plugins: [createTranslations()] },
  })
  await flushPromises()
  return { wrapper, service }
}

test('shows how far the copy of its session is, and stops it', async () => {
  const { wrapper } = await show({})
  expect(wrapper.findAll('section')).toHaveLength(1)
  expect(wrapper.get('h2').text()).toBe('Uploading a folder to web-1: 14 of 35 files')
  expect(wrapper.get('p').text()).toBe('2.0 MB of 4.0 MB. Now: assets/app.css')
  expect(wrapper.get('progress').attributes('value')).toBe('0.5')
  await wrapper.get('[name=stop-copy]').trigger('click')
  await flushPromises()
  expect(wrapper.get('h2').text()).toBe('Upload stopped: 14 of 35 files are on web-1')
  expect(wrapper.get('p').text()).toBe(
    'No file is half written, and the agent is told. 21 files were not copied.',
  )
  expect(wrapper.find('progress').exists()).toBe(false)
})

test('leads to what changed, and goes away when closed', async () => {
  const { wrapper } = await show({ state: 'copied', doneFiles: 35, leftOut: 2 })
  expect(wrapper.get('h2').text()).toBe('Uploaded 35 files to web-1')
  expect(wrapper.get('p').text()).toBe('4.0 MB in /srv/public. 2 files were left out.')
  await wrapper.get('[name=see-changes]').trigger('click')
  expect(useViewTabStore().views.map(({ kind }) => kind)).toEqual(['agentchanges'])
  await wrapper.get('[name=close-copy]').trigger('click')
  await flushPromises()
  expect(wrapper.find('section').exists()).toBe(false)
})

test.each<[Partial<FolderCopy>, string]>([
  [
    { state: 'changed' },
    'assets/app.css changed on the host after you saw it, so it was not replaced. 21 files were not copied.',
  ],
  [
    { state: 'cut_off', isUnsure: true },
    'The connection ended. Pegasus cannot tell if assets/app.css is in place. 20 files were not copied.',
  ],
  [
    { state: 'cut_off' },
    'The connection or the access of the agent ended. 21 files were not copied.',
  ],
  [{ state: 'failed' }, 'assets/app.css could not be copied. 21 files were not copied.'],
  [
    { state: 'stopped', isUnsure: true },
    'Pegasus cannot tell if assets/app.css is in place. 20 files were not copied.',
  ],
])('tells how a copy ended: %o', async (over, text) => {
  const { wrapper } = await show(over)
  expect(wrapper.get('p').text()).toBe(text)
})

test('a download has nothing to see in Agent changes', async () => {
  const { wrapper } = await show({ state: 'copied', direction: 'download', doneFiles: 35 })
  expect(wrapper.get('h2').text()).toBe('Downloaded 35 files from web-1')
  expect(wrapper.find('[name=see-changes]').exists()).toBe(false)
})

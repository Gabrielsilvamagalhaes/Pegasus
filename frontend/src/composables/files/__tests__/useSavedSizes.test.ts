import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import { useSavedSizes } from '../useSavedSizes'
import { withFiles } from './withSetup'

async function openInTree() {
  const reach = withFiles({ '/srv/a.conf': 'one', '/srv/app/': '' }, ({ reader, tab }) =>
    useSavedSizes(reader, tab),
  )
  await reach.reader.openRoot('/srv')
  await reach.reader.unfold('/srv/app')
  reach.service.calls = []
  await reach.texts.open(reach.tab().tabId, '/srv/a.conf')
  await flushPromises()
  const file = useOpenFilesStore().filesOf(reach.tab().tabId)[0]
  if (!file) throw new Error('no open file; expected /srv/a.conf')
  const listed = () => reach.service.calls.filter((call) => call.startsWith('listFolder'))
  return { ...reach, file, listed }
}

test('opening a file reads no folder', async () => {
  expect((await openInTree()).listed()).toEqual([])
})

test('a saved file reads its folder again', async () => {
  const { texts, kit, file, listed } = await openInTree()
  kit.write('/srv/a.conf', 'another')
  await texts.save(file)
  await flushPromises()
  expect(listed()).toEqual(['listFolder a /srv'])
  await texts.saveAs(file, '/srv/app/copy.conf')
  await flushPromises()
  expect(listed().at(-1)).toBe('listFolder a /srv/app')
})

test('a file that sudo created shows in the tree', async () => {
  const { texts, tab, listed } = await openInTree()
  const creation = { folder: '/srv/app', owner: 'root' }
  await texts.startNew(tab().tabId, '/srv/app/new.conf', creation)
  const file = useOpenFilesStore().shownIn(tab().tabId)
  if (file) await texts.save(file)
  await flushPromises()
  expect(listed()).toContain('listFolder a /srv/app')
})

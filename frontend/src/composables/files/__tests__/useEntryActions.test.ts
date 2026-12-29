import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { treeRows } from '../../../services/files/treeRows'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import { useSidebarStore } from '../../../stores/window/useSidebarStore'
import type { EntryRow } from '../../../types/files/folderTree'
import { useEntryActions } from '../useEntryActions'
import { withFiles } from './withSetup'

async function openActions() {
  const reach = withFiles({ '/srv/app/': '', '/srv/a.conf': 'x' }, useEntryActions)
  await reach.reader.openRoot('')
  const rowOf = (path: string) =>
    treeRows(reach.reader.tree.value).find((row) => row.key === path) as EntryRow
  return { ...reach, ...reach.tested, rowOf }
}

test('opens a file in the editor and takes the sidebar off it', async () => {
  const { open, rowOf, tab, reader } = await openActions()
  const sidebar = useSidebarStore()
  sidebar.isOver = true
  await open(rowOf('/srv/app'))
  expect([sidebar.isOver, reader.tree.value.unfolded.has('/srv/app')]).toEqual([true, true])
  await open(rowOf('/srv/a.conf'))
  expect(sidebar.isOver).toBe(false)
  expect(useOpenFilesStore().shownIn(tab().tabId)?.path).toBe('/srv/a.conf')
})

test('goes to the folder of an entry in the terminal', async () => {
  const { goToFolder, rowOf, service, notice } = await openActions()
  await goToFolder(rowOf('/srv/app'))
  await goToFolder(rowOf('/srv/a.conf'))
  expect(service.calls.slice(-2)).toEqual(['goToFolder a /srv/app', 'goToFolder a /srv'])
  expect(notice.value).toBeNull()
})

test('copies the command when the terminal is not at a prompt, and says so', async () => {
  const { goToFolder, rowOf, service, notice, clipboard } = await openActions()
  service.failures.goToFolder = filesError('not_at_prompt', { command: "cd '/srv/app'" })
  await goToFolder(rowOf('/srv/app'))
  expect(clipboard.text).toBe("cd '/srv/app'")
  expect(notice.value?.text).toContain("on the clipboard: cd '/srv/app'")
  expect(notice.value?.isFailure).toBe(false)
  service.failures.goToFolder = filesError('no_command')
  await goToFolder(rowOf('/srv/app'))
  expect(notice.value).toMatchObject({ isFailure: true })
})

test('copies the path as it is and shows it as it is safe', async () => {
  const { copyPath, clipboard, notice } = await openActions()
  await copyPath('/srv/a\u202Eb')
  expect(clipboard.text).toBe('/srv/a\u202Eb')
  expect(notice.value?.text).toBe('Copied /srv/a\uFFFDb')
})

test('says why a download did not start', async () => {
  const { download, service, notice } = await openActions()
  service.failures.downloadFile = filesError('not_found', { path: '/srv/a.conf' })
  await download('/srv/a.conf')
  expect(notice.value).toEqual({ text: '/srv/a.conf is not on the server.', isFailure: true })
  service.failures = {}
  await download('/srv/a.conf')
  expect(notice.value).toBeNull()
})

test('uploads at once when no name is taken, and nothing without a choice', async () => {
  const { upload, service, offer } = await openActions()
  await upload('/srv')
  expect(service.calls.at(-1)).toBe('chooseUploads a /srv')
  service.offer = { id: 'o', names: ['new'], taken: [] }
  await upload('/srv')
  expect([service.calls.at(-1), offer.value]).toEqual(['startUpload o false', null])
})

test.each([
  [true, 'startUpload o true'],
  [false, 'startUpload o false'],
  [null, 'dropUpload o'],
])('asks about names that are taken, and does what %s says', async (answer, call) => {
  const { upload, answerOffer, service, offer } = await openActions()
  service.offer = { id: 'o', names: ['a.conf', 'b'], taken: ['a.conf'] }
  await upload('/srv')
  expect(offer.value).toMatchObject({ folder: '/srv', taken: ['a.conf'] })
  expect(service.calls.at(-1)).toBe('chooseUploads a /srv')
  await answerOffer(answer)
  await flushPromises()
  expect([service.calls.at(-1), offer.value]).toEqual([call, null])
})

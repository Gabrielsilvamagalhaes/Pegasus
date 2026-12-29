import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { fileCopy } from '../../../services/files/__tests__/FakeFilesService'
import { FakeWindowCloseService } from '../../../services/tabs/__tests__/FakeWindowCloseService'
import { useFileCopiesStore } from '../../../stores/files/useFileCopiesStore'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import { useTabClosingStore } from '../../../stores/files/useTabClosingStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useEditorKit } from '../useEditorKit'
import { useFilesFailureText } from '../useFilesFailureText'
import { useOpenFilesUpkeep } from '../useOpenFilesUpkeep'
import { useTabClosing } from '../useTabClosing'
import { withFiles, withSetup } from './withSetup'

const path = '/srv/a.conf'

async function openFiles() {
  const closing = new FakeWindowCloseService()
  const reach = withFiles({ [path]: 'old' }, ({ service, terminal }) => {
    useOpenFilesUpkeep(service, closing)
    return useTabClosing(terminal)
  })
  await reach.texts.open(reach.tab().tabId, path)
  return { ...reach, closing, closeTab: reach.tested, tabId: reach.tab().tabId }
}

test('a tab with a text that is not saved closes after a question alone', async () => {
  const { closeTab, kit, tabId } = await openFiles()
  const tabs = useTabStore()
  kit.write(path, 'mine')
  closeTab(tabId)
  expect([tabs.tabs.length, useTabClosingStore().asked]).toEqual([1, tabId])
  kit.write(path, 'old')
  closeTab(tabId)
  await flushPromises()
  expect(tabs.tabs).toEqual([])
  expect(useOpenFilesStore().files).toEqual([])
})

test('the backend knows how many texts closing the window would lose', async () => {
  const { closing, kit, texts } = await openFiles()
  kit.write(path, 'mine')
  await flushPromises()
  expect(closing.unsavedFiles).toBe(1)
  await texts.save(useOpenFilesStore().files[0] as never)
  await flushPromises()
  expect(closing.unsavedFiles).toBe(0)
})

test('hears about the copies', async () => {
  const { service } = await openFiles()
  service.copy(fileCopy())
  expect(useFileCopiesStore().copies).toHaveLength(1)
})

test('a failure shows its paths safely and its sizes for people', () => {
  const { result: textOf } = withSetup(() => useFilesFailureText())
  const params = { path: '/srv/a\u202Eb' }
  expect(textOf({ code: 'files.not_found', detail: '', params })).toBe(
    '/srv/a\uFFFDb is not on the server.',
  )
  const large = { code: 'files.too_large', detail: '', params: { size: '3145728' } }
  expect(textOf(large)).toContain('3.0 MB')
})

test('the editor gets a word for each of its own', async () => {
  const { kit } = await openFiles()
  const { result: loadKit } = withSetup(() => useEditorKit(kit.load))
  await loadKit()
  expect(kit.phrases).toMatchObject({
    next: 'Next',
    '$ unchanged lines': '$ lines without a change',
  })
})

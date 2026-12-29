import { expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { OpenFile } from '../../../types/files/openFile'
import { withFiles } from './withSetup'

const path = '/srv/a.conf'

async function openFile() {
  const reach = withFiles({ [path]: 'old' }, () => null)
  const { tabId } = reach.tab()
  await reach.texts.open(tabId, path)
  const file = useOpenFilesStore().shownIn(tabId) as OpenFile
  return { ...reach, tabId, file, write: (text: string) => reach.kit.write(path, text) }
}

test('opens a file, and saves what was typed', async () => {
  const { file, write, texts, service } = await openFile()
  expect([file.isChanged, file.isBusy, file.trouble]).toEqual([false, false, null])
  write('new')
  expect(file.isChanged).toBe(true)
  await texts.save(file)
  expect([service.textOf(path), file.isChanged]).toEqual(['new', false])
  write('newer')
  await texts.save(file)
  expect(service.textOf(path)).toBe('newer')
})

test('a file without unsaved text is read again when it is opened again', async () => {
  const { file, write, texts, service, tabId, kit } = await openFile()
  service.put(path, 'from the terminal')
  await texts.open(tabId, path)
  expect([kit.buffers.length, kit.buffers[0]?.text]).toEqual([1, 'from the terminal'])
  write('mine')
  service.put(path, 'theirs')
  await texts.open(tabId, path)
  await texts.refresh(tabId)
  expect([kit.buffers[0]?.text, file.isChanged]).toEqual(['mine', true])
})

test('what the user types while a file is read again is kept', async () => {
  const { write, texts, service, tabId, kit } = await openFile()
  service.put(path, 'theirs')
  const reading = texts.refresh(tabId)
  write('mine')
  await reading
  expect(kit.buffers[0]?.text).toBe('mine')
})

test('a change on the server stops a save until the user chooses', async () => {
  const { file, write, texts, service } = await openFile()
  write('mine')
  service.put(path, 'theirs')
  await texts.save(file)
  expect([file.trouble?.code, service.textOf(path)]).toEqual(['files.changed', 'theirs'])
  await texts.saveOver(file)
  expect([file.trouble, service.textOf(path)]).toEqual([null, 'mine'])
})

test('a change after the choice stops the save again', async () => {
  const { file, write, texts, service } = await openFile()
  write('mine')
  service.put(path, 'theirs')
  await texts.save(file)
  service.put(path, 'theirs again')
  await texts.saveOver(file)
  expect([file.trouble?.code, service.textOf(path)]).toEqual(['files.changed', 'theirs again'])
})

test('a deleted file is written again when the user wants that', async () => {
  const { file, write, texts, service } = await openFile()
  write('mine')
  service.remove(path)
  await texts.save(file)
  expect(file.trouble?.params.version).toBe('none')
  await texts.saveOver(file)
  expect(service.textOf(path)).toBe('mine')
})

test('loads the text of the server over an unsaved one', async () => {
  const { file, write, texts, service, kit } = await openFile()
  write('mine')
  service.put(path, 'theirs')
  await texts.loadTheirs(file)
  expect([kit.buffers[0]?.text, file.isChanged]).toEqual(['theirs', false])
})

test('goes on with a copy elsewhere, and stays when there is none', async () => {
  const { file, write, texts, service } = await openFile()
  service.put('/srv/taken', 'x')
  service.failures.saveFile = filesError('not_writable')
  write('mine')
  await texts.save(file)
  const refused = await texts.saveAs(file, '/srv/taken')
  expect([refused?.code, file.path]).toEqual(['files.exists', path])
  expect([file.trouble?.code, file.isChanged]).toEqual(['files.not_writable', true])
  expect(await texts.saveAs(file, '/srv/copy')).toBeNull()
  expect([file.path, file.trouble, file.isChanged]).toEqual(['/srv/copy', null, false])
  expect(service.textOf('/srv/copy')).toBe('mine')
})

test('an unsaved text is saved in the session after a reconnection', async () => {
  const { file, write, texts, service, terminal, tabId } = await openFile()
  write('mine')
  service.failures.saveFile = filesError('connection_lost')
  await texts.save(file)
  expect([file.isChanged, file.trouble?.code]).toEqual([true, 'files.connection_lost'])
  service.failures = {}
  useTabStore().replaceSession(terminal, tabId, liveSession('next'))
  await texts.save(file)
  expect(service.calls.at(-1)).toBe(`saveFile next ${path}`)
  expect(service.textOf(path)).toBe('mine')
})

test('a file that is no text has a trouble and no buffer', async () => {
  const { service, texts, tabId } = await openFile()
  service.failures.openFile = filesError('not_text', { size: '10' })
  await texts.open(tabId, '/srv/b.gz')
  const file = useOpenFilesStore().shownIn(tabId)
  expect([file?.buffer, file?.trouble?.code]).toEqual([null, 'files.not_text'])
})

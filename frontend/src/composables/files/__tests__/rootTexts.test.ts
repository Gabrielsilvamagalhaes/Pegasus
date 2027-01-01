import { expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import type { OpenFile } from '../../../types/files/openFile'
import { withFiles } from './withSetup'

const path = '/etc/app.conf'

/** A file of root, which sudo opens for the password "right". */
async function openFileOfRoot(isClosed = false) {
  const reach = withFiles({}, () => null)
  reach.service.put(path, 'old', { lockedBy: 'root', isClosed })
  reach.service.sudoPassword = 'right'
  const { tabId } = reach.tab()
  await reach.texts.open(tabId, path)
  const file = useOpenFilesStore().shownIn(tabId) as OpenFile
  return { ...reach, tabId, file, write: (text: string) => reach.kit.write(path, text) }
}

test('a file of root is saved with the password that sudo asks for', async () => {
  const { file, write, texts, service } = await openFileOfRoot()
  write('new')
  await texts.save(file)
  expect(file.question).toMatchObject({ kind: 'save', isRefused: false })
  expect([service.textOf(path), file.trouble, file.isBusy]).toEqual(['old', null, false])
  await file.question?.send('wrong')
  expect([file.question?.isRefused, file.isChanged]).toEqual([true, true])
  await file.question?.send('right')
  expect([service.textOf(path), file.question, file.isChanged]).toEqual(['new', null, false])
  expect(file.done).toEqual({ creation: null })
  expect(service.calls.some((call) => call.startsWith('saveFile '))).toBe(false)
})

test('nothing is asked where sudo wants no password', async () => {
  const { file, write, texts, service } = await openFileOfRoot()
  service.sudoPassword = ''
  write('new')
  await texts.save(file)
  expect([service.textOf(path), file.question]).toEqual(['new', null])
})

test('a file that turns out to be of another user is saved by sudo from then on', async () => {
  const { file, write, texts, service } = await openFileOfRoot()
  file.lockedBy = ''
  service.sudoPassword = ''
  write('new')
  await texts.save(file)
  expect([file.trouble?.code, file.lockedBy]).toEqual(['files.not_writable', 'root'])
  await texts.save(file)
  expect([file.trouble, service.textOf(path)]).toEqual([null, 'new'])
})

test('a closed file opens with sudo and is not read again without it', async () => {
  const { file, texts, service, tabId, kit } = await openFileOfRoot(true)
  expect([file.buffer, file.trouble?.code]).toEqual([null, 'files.no_permission'])
  await texts.openAsRoot(file)
  expect(file.question?.kind).toBe('open')
  await file.question?.send('right')
  expect([kit.buffers[0]?.text, file.trouble, file.isRoots]).toEqual(['old', null, true])
  service.calls = []
  await texts.refresh(tabId)
  await texts.open(tabId, path)
  expect(service.calls).toEqual([])
})

test('a change on the server stops a save by sudo too', async () => {
  const { file, write, texts, service } = await openFileOfRoot(true)
  service.sudoPassword = ''
  await texts.openAsRoot(file)
  write('mine')
  service.put(path, 'theirs', { lockedBy: 'root', isClosed: true })
  await texts.save(file)
  expect(file.trouble?.code).toBe('files.changed')
  const seen: string[] = []
  await texts.readTheirs(file, ({ text }) => seen.push(text))
  expect(seen).toEqual(['theirs'])
  await texts.saveOver(file)
  expect([service.textOf(path), file.trouble]).toEqual(['mine', null])
})

test('a new file in a folder of root is there after its first save', async () => {
  const { texts, service, tabId, kit } = await openFileOfRoot()
  service.sudoPassword = ''
  const creation = { folder: '/etc', owner: 'root' }
  await texts.startNew(tabId, '/etc/new.conf', creation)
  const file = useOpenFilesStore().shownIn(tabId) as OpenFile
  kit.write('/etc/new.conf', 'text')
  kit.write('/etc/new.conf', '')
  expect(file.isChanged).toBe(true)
  await texts.refresh(tabId)
  expect(file.trouble).toBeNull()
  await texts.save(file)
  expect([service.textOf('/etc/new.conf'), file.isChanged, file.lockedBy]).toEqual([
    '',
    false,
    'root',
  ])
  expect([file.creation, file.done]).toEqual([null, { creation }])
  kit.write('/etc/new.conf', 'more')
  await texts.save(file)
  expect(service.calls.at(-1)).toBe('saveFileAsRoot a /etc/new.conf')
})

test('a copy elsewhere is a file of the user', async () => {
  const { file, write, texts, service } = await openFileOfRoot()
  write('mine')
  service.failures.saveFileAsRoot = filesError('sudo_not_allowed')
  await texts.save(file)
  expect([file.trouble?.code, file.question]).toEqual(['files.sudo_not_allowed', null])
  expect(await texts.saveAs(file, '/srv/copy')).toBeNull()
  expect([file.lockedBy, file.trouble]).toEqual(['', null])
})

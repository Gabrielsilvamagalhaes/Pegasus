import { expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import type { OpenFile } from '../../../types/files/openFile'
import { useTroubleActions } from '../useTroubleActions'
import { withFiles } from './withSetup'

const path = '/srv/a.conf'

async function openChanged() {
  const lines: number[] = []
  const goToLine = (line: number) => lines.push(line)
  const reach = withFiles({ [path]: 'old' }, (files) => useTroubleActions({ ...files, goToLine }))
  const { tabId } = reach.tab()
  await reach.texts.open(tabId, path)
  const file = useOpenFilesStore().shownIn(tabId) as OpenFile
  reach.kit.write(path, 'mine')
  reach.service.put(path, 'theirs')
  await reach.texts.save(file)
  return { ...reach, ...reach.tested, file, lines }
}

test('the difference is with what is on the server now, and that is what mine replaces', async () => {
  const { run, file, service, difference } = await openChanged()
  service.put(path, 'theirs, later')
  await run(file, 'difference')
  expect(difference.value).toEqual({ path, theirs: 'theirs, later', mine: 'mine' })
  await run(file, 'mine')
  expect([service.textOf(path), file.trouble]).toEqual(['mine', null])
})

test('theirs replaces mine', async () => {
  const { run, file, kit } = await openChanged()
  await run(file, 'theirs')
  expect([kit.buffers[0]?.text, file.isChanged]).toEqual(['theirs', false])
})

test('the text can be copied, and saved elsewhere', async () => {
  const { run, file, clipboard, copied } = await openChanged()
  await run(file, 'copyText')
  expect(clipboard.text).toBe('mine')
  await run(file, 'copyElsewhere')
  expect(copied.value).toBe(file)
})

test('says why a button did nothing', async () => {
  const { run, file, service, troubleOfAction } = await openChanged()
  service.failures.downloadFile = filesError('dialog')
  await run(file, 'download')
  expect(troubleOfAction.value?.code).toBe('files.dialog')
  await run(file, 'retrySave')
  expect(troubleOfAction.value).toBeNull()
  expect(file.trouble?.code).toBe('files.changed')
})

test('tries again to open what did not open', async () => {
  const { run, texts, service, tab } = await openChanged()
  await texts.open(tab().tabId, '/srv/late')
  const late = useOpenFilesStore().shownIn(tab().tabId) as OpenFile
  expect(late.trouble?.code).toBe('files.not_found')
  service.put('/srv/late', 'here')
  await run(late, 'retry')
  expect([late.trouble, late.buffer !== null]).toEqual([null, true])
})

test('goes on with sudo, and goes to the line of a mistake', async () => {
  const { run, file, service, lines } = await openChanged()
  service.put(path, 'old', { lockedBy: 'root' })
  await run(file, 'saveAsRoot')
  expect([service.textOf(path), service.calls.at(-1)]).toEqual(['mine', `saveFileAsRoot a ${path}`])
  await run(file, 'openAsRoot')
  expect(file.isRoots).toBe(true)
  file.trouble = { code: 'files.sudoers_mistake', detail: '', params: { line: '9' } }
  await run(file, 'goToLine')
  expect(lines).toEqual([9])
})

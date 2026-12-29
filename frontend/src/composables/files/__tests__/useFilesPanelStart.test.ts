import { expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useSessionDirectoryStore } from '../../../stores/terminal/useSessionDirectoryStore'
import { useFilesPanelStart } from '../useFilesPanelStart'
import { withFiles } from './withSetup'

function startAt(directory: string) {
  const reach = withFiles({ '/etc/hosts': '', '/srv/app/': '' }, ({ reader, tab }) => {
    useSessionDirectoryStore().note('a', directory)
    return useFilesPanelStart(reader, tab)
  })
  return { ...reach, ...reach.tested }
}

test('starts where the shell is', async () => {
  const { start, reader, terminalFolder } = startAt('/etc')
  await start()
  expect([reader.tree.value.root, terminalFolder.value]).toEqual(['/etc', '/etc'])
})

test.each(['', '/gone', '/ho\uFFFDme', 'relative'])(
  'starts at the home folder when the shell is at %j',
  async (directory) => {
    const { start, reader, failure } = startAt(directory)
    await start()
    expect([reader.tree.value.root, failure.value]).toEqual(['/srv', null])
  },
)

test('says why nothing shows, and does not ask twice for the same', async () => {
  const { start, service, failure } = startAt('/etc')
  service.failures.listFolder = filesError('no_sftp')
  await start()
  expect([failure.value?.code, service.calls.length]).toEqual(['files.no_sftp', 1])
  service.failures = {}
  await start()
  expect(failure.value).toBeNull()
})

test('reads again after a reconnection alone', async () => {
  const { start, service, terminal, tab, reader } = startAt('/srv')
  await start()
  await reader.unfold('/srv/app')
  service.calls = []
  await start()
  expect(service.calls).toEqual([])
  useTabStore().replaceSession(terminal, tab().tabId, liveSession('next'))
  await start()
  expect(service.calls).toEqual(['listFolder next /srv', 'listFolder next /srv/app'])
})

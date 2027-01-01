import { expect, test } from 'vitest'
import type { FileCopy } from '../../../types/files/files'
import {
  createWailsFilesService,
  type FilesBindings,
  type FilesEventSource,
  type SentCopyChange,
} from '../wailsFilesService'

/** Keeps the calls as text and answers with something of the right shape. */
class FakeFilesBindings implements FilesBindings {
  calls: string[] = []
  stopped = 0

  private async answer<Result>(call: string, args: unknown[], result: Result): Promise<Result> {
    this.calls.push([call, ...args].join(' '))
    return result
  }

  ListFolder = (...args: string[]) => {
    const entries = [
      { name: 'a', kind: 'folder', isLink: true, size: 0, isClosed: false },
      { name: 'b', kind: 'pipe', isLink: false, size: 0, isClosed: false },
    ]
    const isEmpty = args[1] === '/empty'
    const listing = { path: '/srv', entries: isEmpty ? null : entries, isCut: false, unlisted: 1 }
    return this.answer('ListFolder', args, listing)
  }
  OpenFile = (...args: string[]) =>
    this.answer('OpenFile', args, { path: '/a', text: 'x', version: 'v1', lockedBy: '' })
  SaveFile = (...args: string[]) => this.answer('SaveFile', args, 'v2')
  SaveNewFile = (...args: string[]) => this.answer('SaveNewFile', args, 'v3')
  ListFolderAsRoot = (...args: string[]) =>
    this.answer('ListFolderAsRoot', args, { path: '/r', entries: null, isCut: false, unlisted: 0 })
  OpenFileAsRoot = (...args: string[]) =>
    this.answer('OpenFileAsRoot', args, { path: '/a', text: 'x', version: 'v4', lockedBy: 'root' })
  SaveFileAsRoot = (...args: string[]) => this.answer('SaveFileAsRoot', args, 'v5')
  SaveNewFileAsRoot = (...args: string[]) => this.answer('SaveNewFileAsRoot', args, 'v6')
  CreateFile = (...args: string[]) => this.answer('CreateFile', args, '/f')
  CreateFolder = (...args: string[]) => this.answer('CreateFolder', args, '/d')
  RenameEntry = (...args: string[]) => this.answer('RenameEntry', args, '/r')
  DeleteEntry = (...args: unknown[]) =>
    Object.assign(this.answer('DeleteEntry', args, undefined), { cancel: () => this.stopped++ })
  DownloadFile = (...args: string[]) => this.answer('DownloadFile', args, undefined)
  ChooseUploads = (...args: string[]) =>
    this.answer('ChooseUploads', args, { id: 'o', names: null, taken: null })
  StartUpload = (...args: unknown[]) => this.answer('StartUpload', args, undefined)
  DropUpload = (...args: string[]) => this.answer('DropUpload', args, undefined)
  CancelCopy = (...args: string[]) => this.answer('CancelCopy', args, undefined)
  GoToFolder = (...args: string[]) => this.answer('GoToFolder', args, undefined)
}

class FakeCopyEvents implements FilesEventSource {
  listener: ((event: { data: SentCopyChange }) => void) | null = null

  On(_: string, listener: (event: { data: SentCopyChange }) => void): () => void {
    this.listener = listener
    return () => {
      this.listener = null
    }
  }
}

function createService() {
  const bindings = new FakeFilesBindings()
  const events = new FakeCopyEvents()
  return { bindings, events, service: createWailsFilesService(bindings, events) }
}

test('reads a folder, and takes what it does not know for something else', async () => {
  const { service } = createService()
  const listing = await service.listFolder('s', '/srv')
  expect(listing.entries.map(({ kind }) => kind)).toEqual(['folder', 'other'])
  expect(listing.unlisted).toBe(1)
  expect((await service.listFolder('s', '/empty')).entries).toEqual([])
})

test('passes every call on as it is', async () => {
  const { bindings, service } = createService()
  expect((await service.openFile('s', '/a')).version).toBe('v1')
  expect(await service.saveFile('s', '/a', 'text', 'v1')).toBe('v2')
  expect(await service.saveNewFile('s', '/b', 'text')).toBe('v3')
  expect(await service.createFile('s', '/', 'f')).toBe('/f')
  expect(await service.createFolder('s', '/', 'd')).toBe('/d')
  expect(await service.renameEntry('s', '/a', 'r')).toBe('/r')
  expect(await service.chooseUploads('s', '/')).toEqual({ id: 'o', names: [], taken: [] })
  await service.downloadFile('s', '/a')
  await service.startUpload('o', true)
  await service.dropUpload('o')
  await service.cancelCopy('c')
  await service.goToFolder('s', '/srv')
  expect(bindings.calls).toEqual([
    'OpenFile s /a',
    'SaveFile s /a text v1',
    'SaveNewFile s /b text',
    'CreateFile s / f',
    'CreateFolder s / d',
    'RenameEntry s /a r',
    'ChooseUploads s /',
    'DownloadFile s /a',
    'StartUpload o true',
    'DropUpload o',
    'CancelCopy c',
    'GoToFolder s /srv',
  ])
})

test('a deletion that is given up is stopped in the backend', async () => {
  const { bindings, service } = createService()
  const stopping = new AbortController()
  const deletion = service.deleteEntry('s', '/a', true, stopping.signal)
  stopping.abort()
  await deletion
  expect([bindings.calls, bindings.stopped]).toEqual([['DeleteEntry s /a true'], 1])
})

test('reads the news about a copy until it is unsubscribed', () => {
  const { events, service } = createService()
  const heard: FileCopy[] = []
  const stop = service.onCopyChanged((copy) => heard.push(copy))
  const { failure: _, ...copy } = {
    ...{ id: 'c', sessionId: 's', folder: '/', name: 'a', done: 0, total: 1, bytes: 0, size: 1 },
    ...{ direction: 'upload', state: 'failed', failure: null },
  }
  events.listener?.({ data: { copy, failure: { code: 'files.refused', detail: 'd' } } })
  events.listener?.({ data: { copy: { ...copy, state: 'new' }, failure: null } })
  expect(heard[0]?.failure).toEqual({ code: 'files.refused', detail: 'd', params: {} })
  expect(heard.map(({ state, direction }) => [state, direction])).toEqual([
    ['failed', 'upload'],
    ['running', 'upload'],
  ])
  stop()
  expect(events.listener).toBeNull()
})

test('passes the calls by sudo on with the password last', async () => {
  const { bindings, service } = createService()
  expect((await service.listFolderAsRoot('s', '/r', 'pw')).entries).toEqual([])
  expect((await service.openFileAsRoot('s', '/a', 'pw')).lockedBy).toBe('root')
  expect(await service.saveFileAsRoot('s', '/a', 'text', 'v4', 'pw')).toBe('v5')
  expect(await service.saveNewFileAsRoot('s', '/b', 'text', '')).toBe('v6')
  expect(bindings.calls).toEqual([
    'ListFolderAsRoot s /r pw',
    'OpenFileAsRoot s /a pw',
    'SaveFileAsRoot s /a text v4 pw',
    'SaveNewFileAsRoot s /b text ',
  ])
})

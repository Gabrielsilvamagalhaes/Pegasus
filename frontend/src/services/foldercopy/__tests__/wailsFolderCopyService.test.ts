import { expect, test } from 'vitest'
import {
  createWailsFolderCopyService,
  type FolderCopyBindings,
  type SentFolderCopy,
} from '../wailsFolderCopyService'
import { folderCopy } from './FakeFolderCopyService'

class FakeFolderCopyBindings implements FolderCopyBindings {
  copies: SentFolderCopy[] | null = null
  readonly calls: string[][] = []

  async ListFolderCopies(): Promise<SentFolderCopy[] | null> {
    return this.copies
  }

  async StopFolderCopy(id: string): Promise<void> {
    this.calls.push(['stop', id])
  }

  async CloseFolderCopy(id: string): Promise<void> {
    this.calls.push(['close', id])
  }
}

test('lists the copies, stops and closes them', async () => {
  const bindings = new FakeFolderCopyBindings()
  let tell = (): void => {}
  const events = {
    On: (_: string, listener: () => void) => {
      tell = listener
      return () => {}
    },
  }
  const service = createWailsFolderCopyService(bindings, events)
  expect(await service.list()).toEqual([])
  bindings.copies = [folderCopy(), { ...folderCopy(), state: 'eaten' }]
  expect((await service.list()).map(({ state }) => state)).toEqual(['copying', 'failed'])
  let told = 0
  service.onChanged(() => {
    told += 1
  })
  tell()
  expect(told).toBe(1)
  await service.stop('a')
  await service.close('b')
  expect(bindings.calls).toEqual([
    ['stop', 'a'],
    ['close', 'b'],
  ])
})

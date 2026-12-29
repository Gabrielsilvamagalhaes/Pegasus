import { expect, test } from 'vitest'
import { createWailsShareService, type ShareBindings } from '../wailsShareService'

class FakeShareBindings implements ShareBindings {
  readonly calls: string[] = []

  constructor(private readonly access = 'open') {}

  async TabAccess(id: string): Promise<string> {
    this.calls.push(`access ${id}`)
    return this.access
  }

  async SetTabPrivate(id: string, isPrivate: boolean): Promise<void> {
    this.calls.push(`private ${id} ${isPrivate}`)
  }

  async NoteShownTab(id: string): Promise<void> {
    this.calls.push(`shown "${id}"`)
  }
}

test('passes each call on, and no tab on screen as an empty ID', async () => {
  const bindings = new FakeShareBindings('private')
  const service = createWailsShareService(bindings)
  expect(await service.tabAccess('mine')).toBe('private')
  await service.setPrivate('mine', true)
  await service.noteShownTab('mine')
  await service.noteShownTab(null)
  expect(bindings.calls).toEqual(['access mine', 'private mine true', 'shown "mine"', 'shown ""'])
})

test('an access this window does not know offers nothing', async () => {
  const service = createWailsShareService(new FakeShareBindings('sometimes'))
  expect(await service.tabAccess('mine')).toBe('out_of_reach')
})

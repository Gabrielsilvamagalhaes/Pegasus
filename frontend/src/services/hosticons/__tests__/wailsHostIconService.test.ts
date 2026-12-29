import { expect, test } from 'vitest'
import { automaticIcon } from '../../../types/hosticons/hostIcon'
import { fitInSquare } from '../drawIconImage'
import { createWailsHostIconService, type HostIconBindings } from '../wailsHostIconService'

type BoundIcon = Parameters<HostIconBindings['SetHostIcon']>[1]

class FakeHostIconBindings implements HostIconBindings {
  chosen = ''
  readonly saved: { hostId: string; icon: BoundIcon; system: string }[] = []

  async ListHostIcons(): Promise<{ hostId: string; icon: BoundIcon; system: string }[] | null> {
    return this.saved.length ? this.saved : null
  }

  async SetHostIcon(hostId: string, icon: BoundIcon): Promise<void> {
    this.saved.push({ hostId, icon, system: 'ubuntu' })
  }

  async ChooseIconImage(): Promise<string> {
    return this.chosen
  }
}

function serviceOver(bindings: HostIconBindings, listeners: (() => void)[] = []) {
  const events = {
    On: (_name: string, listener: () => void) => {
      listeners.push(listener)
      return () => listeners.splice(0)
    },
  }
  return createWailsHostIconService(bindings, events, async (url) => `small ${url}`)
}

test('lists and saves the icons', async () => {
  const service = serviceOver(new FakeHostIconBindings())
  expect(await service.list()).toEqual([])
  await service.save('a', automaticIcon)
  expect(await service.list()).toEqual([{ hostId: 'a', icon: automaticIcon, system: 'ubuntu' }])
})

test('draws the chosen image small, and nothing without a choice', async () => {
  const bindings = new FakeHostIconBindings()
  const service = serviceOver(bindings)
  expect(await service.chooseImage()).toBe('')
  bindings.chosen = 'data:x'
  expect(await service.chooseImage()).toBe('small data:x')
})

test('tells about a change until it is stopped', () => {
  const listeners: (() => void)[] = []
  let changes = 0
  const stop = serviceOver(new FakeHostIconBindings(), listeners).onChanged(() => {
    changes += 1
  })
  listeners[0]?.()
  stop()
  expect([changes, listeners.length]).toEqual([1, 0])
})

test.each([
  [200, 100, { x: 0, y: 16, width: 64, height: 32 }],
  [16, 32, { x: 16, y: 0, width: 32, height: 64 }],
  [0, 0, { x: 0, y: 0, width: 64, height: 64 }],
])('fits a picture of %i by %i in the square', (width, height, placed) => {
  expect(fitInSquare(width, height, 64)).toEqual(placed)
})

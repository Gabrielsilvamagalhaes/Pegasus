import { expect, test } from 'vitest'
import { rememberLook } from '../rememberLook'
import { FakeWebStorage } from './FakeOpening'

test('keeps each look of the window until it is stopped', async () => {
  const storage = new FakeWebStorage()
  const root = document.createElement('div')
  const kept = () => storage.getItem('pegasus.look')
  const stop = rememberLook(root, storage)
  root.style.setProperty('--surface', '#ffffff')
  await new Promise((resolve) => setTimeout(resolve))
  expect(kept()).toContain('#ffffff')
  stop()
  root.style.setProperty('--surface', '#000000')
  await new Promise((resolve) => setTimeout(resolve))
  expect(kept()).toContain('#ffffff')
})

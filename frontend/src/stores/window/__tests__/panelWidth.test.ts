import { expect, test } from 'vitest'
import { FakeChatWidthStorage } from '../../../services/window/__tests__/FakeChatWidthStorage'
import { createPanelWidth } from '../panelWidth'

const limits = { usual: 400, narrowest: 320, widest: 760 }

test('keeps the width within the limits, and between runs', () => {
  const storage = new FakeChatWidthStorage()
  const panel = createPanelWidth(limits)
  panel.load(storage)
  expect(panel.width.value).toBe(400)
  panel.resize(5000)
  expect([panel.width.value, storage.saved]).toEqual([760, null])
  panel.resize(500.4)
  panel.keep(storage)
  const next = createPanelWidth(limits)
  next.load(storage)
  expect(next.width.value).toBe(500)
  next.resize(1)
  expect(next.width.value).toBe(320)
})

import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeFontSizeStorage } from '../../../services/terminal/__tests__/FakeFontSizeStorage'
import { useTerminalFontSize } from '../useTerminalFontSize'

beforeEach(() => setActivePinia(createPinia()))

test('applies font shortcuts to the remembered size', () => {
  const storage = new FakeFontSizeStorage()
  storage.saved = 16
  const fontSize = useTerminalFontSize(storage)
  fontSize.apply('fontLarger')
  fontSize.apply('fontLarger')
  fontSize.apply('fontSmaller')
  expect([fontSize.size(), storage.saved]).toEqual([17, 17])
  fontSize.apply('fontReset')
  expect(fontSize.size()).toBe(14)
})

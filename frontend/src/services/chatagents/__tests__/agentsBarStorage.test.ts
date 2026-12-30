import { beforeEach, expect, test } from 'vitest'
import { createLocalAgentsBarStorage } from '../agentsBarStorage'

const key = 'pegasus.chat.agentsBar'
beforeEach(() => localStorage.clear())

test('keeps the look and whether the bar is hidden', () => {
  createLocalAgentsBarStorage(localStorage).save({ look: 'minimal', isShown: false })
  expect(createLocalAgentsBarStorage(localStorage).load()).toEqual({
    look: 'minimal',
    isShown: false,
  })
})

test.each(['', 'nonsense', '{"look":"huge"}'])('shows the full list for %j', (saved) => {
  localStorage.setItem(key, saved)
  expect(createLocalAgentsBarStorage(localStorage).load()).toEqual({ look: 'full', isShown: true })
})

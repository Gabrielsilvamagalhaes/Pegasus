import { beforeEach, expect, it } from 'vitest'
import { createLocalChatEngineStorage } from '../chatEngineStorage'

beforeEach(() => localStorage.clear())

it('keeps the model and the effort between runs', () => {
  createLocalChatEngineStorage(localStorage).save({ model: 'sonnet', effort: 'low' })
  expect(createLocalChatEngineStorage(localStorage).load()).toEqual({
    model: 'sonnet',
    effort: 'low',
  })
})

it.each([null, 'x', '[1]', '{"model":3}'])('has chosen nothing with %s', (saved) => {
  if (saved) localStorage.setItem('pegasus.chat.engine', saved)
  expect(createLocalChatEngineStorage(localStorage).load()).toEqual({ model: '', effort: '' })
})

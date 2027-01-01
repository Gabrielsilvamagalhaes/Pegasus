import { expect, it } from 'vitest'
import { requestText } from '../requestText'

it('joins what a request shows', () => {
  const parts = [
    { text: 'ls ', escaped: false },
    { text: '\\t', escaped: true },
  ]
  expect(requestText({ parts })).toBe('ls \\t')
})

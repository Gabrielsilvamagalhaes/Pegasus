import { expect, test } from 'vitest'
import baseStyles from '../base.css?raw'

test('the window itself never scrolls, so it shows no scroll bar', () => {
  expect(baseStyles).toMatch(/\nhtml \{\s*overflow: hidden;/)
})

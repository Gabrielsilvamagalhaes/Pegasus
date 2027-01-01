import { expect, test } from 'vitest'
import { firstRules } from '../firstRules'

test('takes the first lines that say something', () => {
  expect(firstRules('# web-1\r\n\n  \n- No restarts.\n#no heading\nmore', 3)).toEqual([
    { text: '# web-1', isHeading: true },
    { text: '- No restarts.', isHeading: false },
    { text: '#no heading', isHeading: false },
  ])
  expect(firstRules(' \n', 5)).toEqual([])
})

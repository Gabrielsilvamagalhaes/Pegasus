import { expect, test } from 'vitest'
import { suggestedRest } from '../suggestedRest'

const commands = ['docker ps -a', 'docker compose up -d', 'df -h']

test.each([
  ['d', 'ocker ps -a'],
  ['docker c', 'ompose up -d'],
  ['df', ' -h'],
  ['df -h', ''],
  ['Docker', ''],
  ['', ''],
  [' ', ''],
])('after "%s" there is "%s" left', (line, rest) => {
  expect(suggestedRest(commands, line)).toBe(rest)
})

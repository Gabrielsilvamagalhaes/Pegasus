import { expect, test } from 'vitest'
import { writeMarked } from '../writeMarked'

test('stops at each mark on the way through the chunk', () => {
  const events: string[] = []
  const terminal = {
    write: (piece: string | Uint8Array, onParsed?: () => void) => {
      events.push(new TextDecoder().decode(piece as Uint8Array))
      onParsed?.()
    },
  }
  const marks = [
    { offset: 0, kind: 'command_started' as const },
    { offset: 2, kind: 'line_started' as const },
    { offset: 2, kind: 'command_started' as const },
  ]
  writeMarked(terminal, new TextEncoder().encode('ab→c'), marks, {
    onMark: ({ kind }) => events.push(kind),
    onParsed: () => events.push('parsed'),
  })
  expect(events).toEqual([
    '',
    'command_started',
    'ab',
    'line_started',
    '',
    'command_started',
    '→c',
    'parsed',
  ])
})

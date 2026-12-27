import { expect, test } from 'vitest'
import { readTransferQuestion, splitLines } from '../transferQuestion'

const plain = (text: string) => ({ text, escaped: false })
const escaped = (text: string) => ({ text, escaped: true })
const lineEnd = [escaped('\\n'), plain('\n')]

test('splits at real line ends and drops their shown escape', () => {
  const lines = splitLines([
    plain('a'),
    ...lineEnd,
    plain('b\\n'),
    escaped('\\u202e\\n'),
    plain('\nc'),
  ])
  expect(lines).toEqual([[plain('a')], [plain('b\\n'), escaped('\\u202e')], [plain('c')]])
})

const request = (direction: string, size: string, destination: string, askedRemote = '') =>
  [direction, '/a', '/b', size, destination, askedRemote, 'web-1'].flatMap((line, index) =>
    index === 0 ? [plain(line)] : [...lineEnd, plain(line)],
  )

test('reads the fields of a transfer', () => {
  expect(readTransferQuestion(request('download', '12', 'overwrite'))).toEqual({
    direction: 'download',
    from: [plain('/a')],
    to: [plain('/b')],
    size: 12,
    overwrites: true,
    askedRemote: [],
    hostName: 'web-1',
  })
})

test('reads the path the agent asked for when it leads elsewhere', () => {
  const question = readTransferQuestion(request('upload', '1', 'new', '/link'))
  expect(question?.askedRemote).toEqual([plain('/link')])
})

test('gives up on what it does not know', () => {
  expect(readTransferQuestion(request('copy', '12', 'new'))).toBeNull()
  expect(readTransferQuestion(request('upload', 'many', 'new'))).toBeNull()
  expect(readTransferQuestion(request('upload', '1', 'maybe'))).toBeNull()
  expect(readTransferQuestion([plain('upload')])).toBeNull()
})

import { expect, test } from 'vitest'
import type { ApprovalPart } from '../../../types/approval/approval'
import { readFolderQuestion } from '../folderQuestion'

const plain = (text: string): ApprovalPart[] => [{ text, escaped: false }]

test('reads the summary of a folder', () => {
  const question = readFolderQuestion(
    plain('upload\n/home/u/dist\n/srv/pub\n35\n4600\n6\nmerge\n\nweb-1'),
  )
  expect(question).toMatchObject({
    direction: 'upload',
    from: [{ text: '/home/u/dist' }],
    to: [{ text: '/srv/pub' }],
    files: 35,
    bytes: 4600,
    overwritten: 6,
    creates: false,
    askedRemote: [],
    hostName: 'web-1',
  })
})

test('reads a new folder, and the path that the agent asked for', () => {
  const question = readFolderQuestion(
    plain('download\n/srv/a\n/home/u/a\n1\n2\n0\nnew\n/srv/link\nweb-1'),
  )
  expect(question).toMatchObject({ creates: true, askedRemote: [{ text: '/srv/link' }] })
})

test.each([
  'upload\n/a\n/b\n1\n2\n0\nnew\n',
  'sideload\n/a\n/b\n1\n2\n0\nnew\n\nweb-1',
  'upload\n/a\n/b\n1\n2\n0\nperhaps\n\nweb-1',
  'upload\n/a\n/b\n1\n\n0\nnew\n\nweb-1',
  'upload\n/a\n/b\n-1\n2\n0\nnew\n\nweb-1',
])('does not guess what %j is', (text) => {
  expect(readFolderQuestion(plain(text))).toBeNull()
})

import { expect, test } from 'vitest'
import { hasFullName, imageKey, imageTitle, knownName } from '../imageNames'

const id = 'sha256:3f9a1c07be42aaaa'

test.each([
  ['redis', '7', true, 'redis:7'],
  ['redis', '<none>', false, '3f9a1c07be42'],
  ['<none>', '<none>', false, '3f9a1c07be42'],
])('names %s:%s', (repository, tag, isFull, title) => {
  expect(hasFullName({ id, repository, tag })).toBe(isFull)
  expect(imageTitle({ id, repository, tag })).toBe(title)
})

test('two tags of one image have two keys', () => {
  const image = { id, repository: 'redis' }
  expect(imageKey({ ...image, tag: '7' })).not.toBe(imageKey({ ...image, tag: '8' }))
  expect(knownName('<none>')).toBe('')
})

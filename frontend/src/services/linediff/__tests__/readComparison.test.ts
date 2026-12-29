import { expect, test } from 'vitest'
import { readComparison } from '../readComparison'
import { fileComparison } from './fileComparison'

test('reads lines as they are', () => {
  expect(readComparison(fileComparison())).toEqual(fileComparison())
})

test('reads lists without items', () => {
  const diff = { ...fileComparison().diff, hunks: [{ skipped: 1, lines: null }] }
  expect(readComparison({ ...fileComparison(), diff }).diff.hunks).toEqual([
    { skipped: 1, lines: [] },
  ])
  expect(
    readComparison({ ...fileComparison(), diff: { ...diff, hunks: null } }).diff.hunks,
  ).toEqual([])
})

test('never reads an unknown outcome as a file without changes', () => {
  expect(readComparison({ ...fileComparison(), outcome: 'folded' }).outcome).toBe('not_kept')
})

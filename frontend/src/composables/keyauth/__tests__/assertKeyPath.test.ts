import { expect, test } from 'vitest'
import { readCallFailure } from '../../../services/callFailure'
import { assertKeyPath } from '../assertKeyPath'

test.each(['/keys/id', '~/.ssh/id', '  /keys/id  '])('accepts %s', (path) => {
  expect(() => assertKeyPath(path)).not.toThrow()
})

test.each([
  ['', 'keyauth.path_required'],
  ['   ', 'keyauth.path_required'],
  ['id_ed25519', 'keyauth.path_relative'],
  ['./id', 'keyauth.path_relative'],
  ['~', 'keyauth.path_relative'],
  ['~other/id', 'keyauth.path_relative'],
])('refuses "%s" as %s', (path, code) => {
  let thrown: unknown
  try {
    assertKeyPath(path)
  } catch (error) {
    thrown = error
  }
  expect(readCallFailure(thrown)).toMatchObject({ code, params: { value: path.trim() } })
})

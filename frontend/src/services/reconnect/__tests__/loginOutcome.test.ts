import { expect, test } from 'vitest'
import { codedError } from '../../credentials/__tests__/FakeCredentialService'
import { readFailedLogin } from '../loginOutcome'

test.each([
  ['terminal.unreachable', 'unreachable'],
  ['terminal.shell_timeout', 'unreachable'],
  ['terminal.unknown', 'unreachable'],
  ['credentials.cancelled', 'cancelled'],
  ['credentials.unanswered', 'cancelled'],
  ['reconnect.credential_needed', 'needs_secret'],
  ['terminal.auth_rejected', 'refused'],
  ['terminal.host_key_rejected', 'refused'],
  ['hosts.not_found', 'refused'],
  ['keyauth.agent_missing', 'refused'],
])('reads %s as %s', (code, kind) => {
  expect(readFailedLogin(codedError(code)).kind).toBe(kind)
})

test('tries again after a failure that nobody coded', () => {
  expect(readFailedLogin(new Error('boom'))).toEqual({ kind: 'unreachable' })
})

test('tells a passphrase from a password', () => {
  const cause = { code: 'reconnect.credential_needed', detail: '', params: { kind: 'passphrase' } }
  expect(readFailedLogin(new Error('needed', { cause }))).toEqual({
    kind: 'needs_secret',
    secretKind: 'passphrase',
  })
})

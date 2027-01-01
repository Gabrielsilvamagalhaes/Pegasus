import { expect, test } from 'vitest'
import { FakeSudoService } from '../../../services/sudo/__tests__/FakeSudoService'
import type { CallHolder } from '../sudoCalls'
import { useSudoAnswer } from '../useSudoAnswer'

/** A call that ends with `outcome` once the password came. */
function waiting(outcome: Partial<CallHolder> = {}) {
  const sent: string[] = []
  const holder: CallHolder = { isBusy: false, trouble: null, question: null }
  const send = async (password: string) => {
    sent.push(password)
    Object.assign(holder, { question: null }, outcome)
  }
  holder.question = { kind: 'save', isRefused: false, send }
  return { holder, sent }
}

const failed = (code: string) => ({ code, detail: '', params: {} })
const typed = { password: 'right', isKept: true }

test('a password that sudo took is kept only when that was wanted', async () => {
  const service = new FakeSudoService()
  const { answer } = useSudoAnswer(service, () => 'h1')
  const { holder, sent } = waiting()
  await answer(holder, { ...typed, isKept: false })
  expect([sent, service.passwords.size]).toEqual([['right'], 0])
  await answer(waiting().holder, typed)
  expect(service.passwords.get('h1')).toBe('right')
})

test.each([
  ['files.sudoers_mistake', true],
  ['files.changed', true],
  ['files.sudo_not_allowed', false],
  ['files.connection_lost', false],
])('after %s the password is kept: %s', async (code, isKept) => {
  const service = new FakeSudoService()
  await useSudoAnswer(service, () => 'h1').answer(waiting({ trouble: failed(code) }).holder, typed)
  expect(service.passwords.has('h1')).toBe(isKept)
})

test('a refused password is not kept', async () => {
  const service = new FakeSudoService()
  const question = { kind: 'save' as const, isRefused: true, send: async () => {} }
  await useSudoAnswer(service, () => 'h1').answer(waiting({ question }).holder, typed)
  expect(service.passwords.size).toBe(0)
})

test('tells when the keyring did not take it, and that only saved hosts have a place', async () => {
  const service = new FakeSudoService()
  service.error = new Error('locked')
  const { answer, keyringFailure, canKeep } = useSudoAnswer(service, () => 'h1')
  await answer(waiting().holder, typed)
  expect([keyringFailure.value?.detail, canKeep()]).toEqual(['locked', true])
  expect(useSudoAnswer(service, () => '').canKeep()).toBe(false)
  expect(useSudoAnswer(null, () => 'h1').canKeep()).toBe(false)
})

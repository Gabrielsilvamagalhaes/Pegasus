import { expect, test } from 'vitest'
import { ref } from 'vue'
import type { PolicyLevel } from '../../../types/policy/hostPolicy'
import { useAutoModeConsent } from '../useAutoModeConsent'

function consentFrom(start: PolicyLevel) {
  const level = ref<PolicyLevel>(start)
  return { level, ...useAutoModeConsent(level) }
}

test('auto mode is shown as picked, but is not the level until it is accepted', () => {
  const { level, picked, isAsking, accept } = consentFrom('allowlist')
  picked.value = 'automatic'
  expect([picked.value, isAsking.value, level.value]).toEqual(['automatic', true, 'allowlist'])
  accept()
  expect([picked.value, isAsking.value, level.value]).toEqual(['automatic', false, 'automatic'])
})

test('a refusal goes back to the level from before', () => {
  const { level, picked, isAsking } = consentFrom('approve_all')
  picked.value = 'automatic'
  isAsking.value = false
  expect([picked.value, level.value]).toEqual(['approve_all', 'approve_all'])
})

test('the other levels, and auto mode that is on already, need no answer', () => {
  const { level, picked, isAsking } = consentFrom('automatic')
  picked.value = 'automatic'
  expect(isAsking.value).toBe(false)
  picked.value = 'approve_all'
  expect([isAsking.value, level.value]).toEqual([false, 'approve_all'])
})

test('an acceptance without a question changes nothing', () => {
  const { level, accept } = consentFrom('allowlist')
  accept()
  expect(level.value).toBe('allowlist')
})

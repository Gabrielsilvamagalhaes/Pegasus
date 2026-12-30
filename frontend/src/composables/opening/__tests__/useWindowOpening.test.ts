import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { defineComponent } from 'vue'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { FakeWindowOpening } from '../../../services/opening/__tests__/FakeOpening'
import { useWindowOpening } from '../useWindowOpening'

enableAutoUnmount(afterEach)

async function openWith(approvals: FakeApprovalService | null) {
  const opening = new FakeWindowOpening()
  mount(
    defineComponent(() => {
      useWindowOpening(opening, approvals)
      return () => null
    }),
  )
  await flushPromises()
  return opening
}

test('the opening goes on once the window is there', async () => {
  expect((await openWith(null)).state).toBe('playing')
  expect((await openWith(new FakeApprovalService())).state).toBe('playing')
})

test('an agent that waits for an answer ends it, also one that asks meanwhile', async () => {
  expect((await openWith(new FakeApprovalService([approvalRequest('a')]))).state).toBe('open')
  const approvals = new FakeApprovalService()
  const opening = await openWith(approvals)
  approvals.ask(approvalRequest('b'))
  await flushPromises()
  expect(opening.state).toBe('open')
})

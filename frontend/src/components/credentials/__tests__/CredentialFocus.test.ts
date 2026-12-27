import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import type { MountedHosts } from '../../hosts/__tests__/mountHosts'
import {
  mountOpenTab,
  pointAt,
  pressDown,
  typeKeys,
  useControlledTime,
  wait,
} from '../../secretentry/__tests__/windowKeyboard'

const agentQuestion = { questionId: 'q2', hostId: 'b', label: 'web-1', opener: 'agent' } as const
const connectFirst = '[data-host=a] [name=connect]'
const activateTab = '[data-tab] [name=activate-tab]'

beforeEach(useControlledTime)
afterEach(() => vi.useRealTimers())

async function ask({ credentials }: MountedHosts, changes = {}): Promise<void> {
  credentials.ask(changes)
  await flushPromises()
}

function isSecretFocused({ wrapper }: MountedHosts): boolean {
  return document.activeElement === wrapper.get('[name=credential]').element
}

// Regressions for issue #5: a question took the focus because nobody was typing.

test('the question of the host the user just asked for opens with the focus', async () => {
  const mounted = await mountOpenTab()
  await pointAt(mounted, connectFirst)
  await wait()
  await ask(mounted)
  expect(isSecretFocused(mounted)).toBe(true)
  await typeKeys('s3cret\n')
  expect(mounted.credentials.answers).toEqual([{ id: 'q1', secret: 's3cret', save: false }])
})

test('the password of the awaited host never answers the question of the agent', async () => {
  const mounted = await mountOpenTab()
  await pointAt(mounted, connectFirst)
  await wait()
  await ask(mounted, agentQuestion)
  expect(isSecretFocused(mounted)).toBe(false)
  await typeKeys('s3c')
  await ask(mounted)
  await typeKeys('ret\n')
  expect(mounted.credentials.answers).toEqual([])
  expect(mounted.terminal.typed).toEqual([])
})

test.each([
  ['the agent asks about the awaited host', { opener: 'agent' }],
  ['it is about another host', { hostId: 'b', label: 'web-1' }],
])('a question opens without the focus when %s', async (_, changes) => {
  const mounted = await mountOpenTab()
  await pointAt(mounted, connectFirst)
  await wait()
  await ask(mounted, changes)
  expect(isSecretFocused(mounted)).toBe(false)
})

// Regression for issue #18 (f27): nothing failed without the check for others.
test('a question that comes together with another opens without the focus', async () => {
  const mounted = await mountOpenTab()
  await pointAt(mounted, connectFirst)
  await wait()
  mounted.credentials.ask()
  mounted.credentials.ask(agentQuestion)
  await flushPromises()
  expect(mounted.wrapper.get('[role=dialog]').text()).toContain('Log in to db-1')
  expect(isSecretFocused(mounted)).toBe(false)
  await typeKeys('s3cret\n')
  expect(mounted.credentials.answers).toEqual([])
})

test('any gesture since the request leaves the question without the focus', async () => {
  const mounted = await mountOpenTab()
  await pointAt(mounted, connectFirst)
  await pressDown('x')
  await wait()
  await ask(mounted)
  expect(isSecretFocused(mounted)).toBe(false)
})

test('a request gives the focus once, not to the next attempt', async () => {
  const mounted = await mountOpenTab()
  await pointAt(mounted, connectFirst)
  await ask(mounted)
  mounted.credentials.settle('q1')
  await flushPromises()
  await wait()
  await pointAt(mounted, '[name=acknowledge-interruption]')
  await ask(mounted, { questionId: 'q3', attempt: 2, reason: 'rejected' })
  expect(isSecretFocused(mounted)).toBe(false)
})

test('typing in the tab the user went back to does not answer the queued question', async () => {
  const mounted = await mountOpenTab()
  await pointAt(mounted, connectFirst)
  await ask(mounted)
  await ask(mounted, agentQuestion)
  await pointAt(mounted, activateTab)
  expect(mounted.wrapper.get('[role=dialog]').text()).toContain('Log in to web-1')
  await typeKeys('ls\n')
  expect(mounted.credentials.answers).toEqual([])
  expect(mounted.terminal.typed).toEqual([])
})

test('picking a tab over an interruption does not give the queued question the keys', async () => {
  const mounted = await mountOpenTab()
  await ask(mounted, { opener: 'agent' })
  await ask(mounted, agentQuestion)
  mounted.credentials.settle('q1')
  await flushPromises()
  await wait()
  await pointAt(mounted, activateTab)
  expect(mounted.wrapper.get('[role=dialog]').text()).toContain('Log in to web-1')
  await typeKeys('ls\n')
  expect(mounted.credentials.answers).toEqual([])
  expect(mounted.terminal.typed).toEqual([])
})

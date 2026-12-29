import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { effectScope } from 'vue'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import { FakeClaudeCodeService } from '../../../services/claudecode/__tests__/FakeClaudeCodeService'
import type { ClaudeCodeRegistration } from '../../../types/claudecode/claudeCode'
import { useClaudeCodeRegistration } from '../../claudecode/useClaudeCodeRegistration'
import { useChatReadiness } from '../useChatReadiness'

let scope = effectScope()
afterEach(() => scope.stop())

async function look(
  registration: Partial<ClaudeCodeRegistration>,
  service = new FakeChatService(),
) {
  scope = effectScope()
  const claudeCode = new FakeClaudeCodeService(registration)
  const looked = scope.run(() => {
    const state = useClaudeCodeRegistration(claudeCode)
    return { ...useChatReadiness(state, service), toggle: state.toggle }
  })
  if (!looked) throw new Error('no readiness')
  const first = looked.stage.value
  await flushPromises()
  return { ...looked, first, claudeCode, service }
}

describe('useChatReadiness', () => {
  it('names what stands in the way', async () => {
    expect((await look({ cliFound: false })).stage.value).toBe('cli_missing')
    expect((await look({ relayPath: '' })).stage.value).toBe('relay_missing')
    expect((await look({ state: 'not_registered' })).stage.value).toBe('not_connected')
    for (const state of ['registered', 'other_command', 'other_scope', 'unknown'] as const) {
      expect((await look({ state })).stage.value).toBe('ready')
    }
    expect((await look({})).first).toBe('looking')
  })

  it('goes from one click to the chat', async () => {
    const { stage, toggle } = await look({})
    const connecting = toggle()
    expect(stage.value).toBe('connecting')
    await connecting
    expect(stage.value).toBe('ready')
  })

  it('looks again when the user comes back from signing in', async () => {
    const service = new FakeChatService()
    service.signedIn = 'signed_out'
    const { stage } = await look({ state: 'registered' }, service)
    expect(stage.value).toBe('signed_out')
    service.signedIn = 'signed_in'
    window.dispatchEvent(new Event('focus'))
    await flushPromises()
    expect(stage.value).toBe('ready')
    window.dispatchEvent(new Event('focus'))
    expect(service.calls).toEqual(['signIn', 'signIn'])
  })

  it('lets the user write when nothing could be read', async () => {
    const service = new FakeChatService()
    service.signIn = async () => Promise.reject(new Error('gone'))
    const { stage, check, claudeCode, isChecking } = await look({ state: 'registered' }, service)
    claudeCode.readError = new Error('gone')
    await check()
    expect(stage.value).toBe('ready')
    expect(isChecking.value).toBe(false)
  })
})

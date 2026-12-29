import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { effectScope } from 'vue'
import { FakeClaudeCodeService } from '../../../services/claudecode/__tests__/FakeClaudeCodeService'
import { useClaudeCodeStore } from '../useClaudeCodeStore'

beforeEach(() => setActivePinia(createPinia()))

describe('useClaudeCodeStore', () => {
  it('gives every caller the same registration and asks the backend once', async () => {
    const service = new FakeClaudeCodeService()
    const store = useClaudeCodeStore()
    const first = store.registrationOf(service)
    await first.toggle()
    expect(store.registrationOf(service)).toBe(first)
    expect(service.listeners.size).toBe(1)
  })

  it('goes on when the component that asked first is gone', () => {
    const service = new FakeClaudeCodeService()
    const component = effectScope()
    const claudeCode = component.run(() => useClaudeCodeStore().registrationOf(service))
    component.stop()
    service.connect(true)
    expect(claudeCode?.agentConnected.value).toBe(true)
  })
})

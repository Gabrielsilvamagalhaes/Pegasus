import { expect, test } from 'vitest'
import type { SudoPrompt } from '../../../types/sudo/sudoPrompt'
import {
  type BackendSudoPrompt,
  createWailsSudoService,
  type SudoBindings,
  type SudoEventSource,
} from '../wailsSudoService'

/** Records the calls that reach the backend. */
class FakeSudoBindings implements SudoBindings {
  prompts: BackendSudoPrompt[] | null = null
  readonly calls: string[][] = []

  async HasSudoPassword(id: string): Promise<boolean> {
    this.calls.push(['has', id])
    return true
  }
  async SaveSudoPassword(id: string, password: string): Promise<void> {
    this.calls.push(['save', id, password])
  }
  async ForgetSudoPassword(id: string): Promise<void> {
    this.calls.push(['forget', id])
  }
  async ListSudoPrompts(): Promise<BackendSudoPrompt[] | null> {
    return this.prompts
  }
}

class FakeSudoEvents implements SudoEventSource {
  listener: ((event: { data: BackendSudoPrompt }) => void) | null = null

  On(_: 'sudo:prompt-changed', listener: (event: { data: BackendSudoPrompt }) => void) {
    this.listener = listener
    return () => {
      this.listener = null
    }
  }
}

test('passwords go to the backend and never come back', async () => {
  const bindings = new FakeSudoBindings()
  const service = createWailsSudoService(bindings, new FakeSudoEvents())
  expect(await service.hasPassword('a')).toBe(true)
  expect(await service.savePassword('a', 'pw')).toBeUndefined()
  expect(await service.forgetPassword('a')).toBeUndefined()
  expect(bindings.calls).toEqual([
    ['has', 'a'],
    ['save', 'a', 'pw'],
    ['forget', 'a'],
  ])
})

test('prompts arrive as a list and as events, and an unknown state is not trusted', async () => {
  const bindings = new FakeSudoBindings()
  const events = new FakeSudoEvents()
  const service = createWailsSudoService(bindings, events)
  expect(await service.listPrompts()).toEqual([])
  bindings.prompts = [{ sessionId: 's', state: 'missing' }]
  expect(await service.listPrompts()).toEqual([{ sessionId: 's', state: 'missing' }])
  const heard: SudoPrompt[] = []
  const stop = service.onPromptChanged((prompt) => heard.push(prompt))
  for (const state of ['rejected', '', 'new_state', 'ticket_left'])
    events.listener?.({ data: { sessionId: 's', state } })
  stop()
  expect(heard.map(({ state }) => state)).toEqual(['rejected', '', 'unconfirmed', 'ticket_left'])
  expect(events.listener).toBeNull()
})

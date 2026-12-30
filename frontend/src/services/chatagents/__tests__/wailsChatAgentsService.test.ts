import { expect, test } from 'vitest'
import {
  type ChatAgentsBindings,
  type ChatAgentsEvent,
  createWailsChatAgentsService,
  type SentChatAgentsStatus,
} from '../wailsChatAgentsService'

const empty = {
  agent: 2,
  revision: 1,
  id: 'c',
  title: '',
  turn: 'idle',
  failure: null,
  context: null,
  items: null,
}

/** Answers as the generated functions do, and notes what they were asked. */
class FakeChatAgentsBindings implements ChatAgentsBindings {
  readonly asked: unknown[] = []
  sent: SentChatAgentsStatus = { isSeveral: true, isPaused: false, front: 1, max: 4, agents: null }
  ChatAgents = async () => this.sent
  LetChatAgentsGoOn = async () => void this.asked.push('goOn')
  SetSeveralChatAgents = async (isSeveral: boolean) => void this.asked.push(isSeveral)
  OpenChatAgent = async () => empty
  SelectChatAgent = async (number: number) => ({ ...empty, agent: number })
  CloseChatAgent = async (number: number) => ({ ...empty, agent: number - 1 })
}

function serviceOver(bindings: ChatAgentsBindings) {
  const heard = new Map<ChatAgentsEvent, () => void>()
  const events = {
    On: (name: ChatAgentsEvent, listener: () => void) => {
      heard.set(name, listener)
      return () => heard.delete(name)
    },
  }
  return { service: createWailsChatAgentsService(bindings, events), heard }
}

test('reads the lists Go leaves out and a state it does not know', async () => {
  const bindings = new FakeChatAgentsBindings()
  const { service } = serviceOver(bindings)
  expect((await service.status()).agents).toEqual([])
  bindings.sent.agents = [{ number: 1, title: '', state: 'new', waitsFor: null, sessions: null }]
  expect((await service.status()).agents).toEqual([
    { number: 1, title: '', state: 'ready', waitsFor: [], sessions: [] },
  ])
})

test('returns the chat that comes to the front', async () => {
  const { service } = serviceOver(new FakeChatAgentsBindings())
  expect(await service.open()).toMatchObject({ agent: 2, items: [] })
  expect(await service.select(3)).toMatchObject({ agent: 3 })
  expect(await service.close(3)).toMatchObject({ agent: 2 })
})

test('passes on the setting and the end of a pause', async () => {
  const bindings = new FakeChatAgentsBindings()
  const { service } = serviceOver(bindings)
  await service.setSeveral(true)
  await service.letGoOn()
  expect(bindings.asked).toEqual([true, 'goOn'])
})

test('also tells when a terminal ends by itself, until nobody listens', () => {
  const { service, heard } = serviceOver(new FakeChatAgentsBindings())
  let told = 0
  const stop = service.onChanged(() => {
    told += 1
  })
  heard.get('chat:agents-changed')?.()
  heard.get('terminal:ended')?.()
  expect(told).toBe(2)
  stop()
  expect(heard.size).toBe(0)
})

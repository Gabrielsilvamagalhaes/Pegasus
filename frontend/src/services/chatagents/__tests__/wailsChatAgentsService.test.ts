import { expect, test } from 'vitest'
import type { ChatEngine } from '../../../types/chat/chatEngine'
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
  waiting: null,
}

/** Answers as the generated functions do, and notes what they were asked. */
class FakeChatAgentsBindings implements ChatAgentsBindings {
  readonly asked: unknown[] = []
  sent: SentChatAgentsStatus = {
    isSeveral: true,
    isPaused: false,
    isResting: false,
    canOpen: true,
    front: 1,
    max: 4,
    agents: null,
    closed: null,
    cameBack: null,
  }
  ChatAgents = async () => this.sent
  LetChatAgentsGoOn = async () => void this.asked.push('goOn')
  ReopensChat = async () => true
  SetReopensChat = async (isOn: boolean) => void this.asked.push(['reopens', isOn])
  SetSeveralChatAgents = async (isSeveral: boolean) => void this.asked.push(isSeveral)
  SetChatAgentsOpening = async (canOpen: boolean) => void this.asked.push(['opening', canOpen])
  ChooseChatAgentEngine = async (number: number, engine: ChatEngine) =>
    void this.asked.push([number, engine])
  ReopenChatAgent = async (number: number) => ({ ...empty, agent: number })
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
  expect(await service.status()).toMatchObject({ agents: [], closed: [], cameBack: [] })
  const kept = { number: 1, title: '', openedBy: 0, ownEngine: null, client: '' }
  bindings.sent.agents = [{ ...kept, state: 'new', waitsFor: null, sessions: null }]
  expect((await service.status()).agents).toEqual([
    { ...kept, state: 'ready', waitsFor: [], sessions: [] },
  ])
})

test('returns the chat that comes to the front', async () => {
  const { service } = serviceOver(new FakeChatAgentsBindings())
  expect(await service.open()).toMatchObject({ agent: 2, items: [] })
  expect(await service.select(3)).toMatchObject({ agent: 3 })
  expect(await service.reopen(4)).toMatchObject({ agent: 4 })
  expect(await service.close(3)).toMatchObject({ agent: 2 })
})

test('passes on the settings, an engine and the end of a pause', async () => {
  const bindings = new FakeChatAgentsBindings()
  const { service } = serviceOver(bindings)
  await service.setSeveral(true)
  await service.setOpening(false)
  const engine = { model: 'haiku', effort: '' }
  await service.chooseEngine(2, engine)
  await service.letGoOn()
  await service.setReopensChat(false)
  expect(await service.reopensChat()).toBe(true)
  expect(bindings.asked).toEqual([
    true,
    ['opening', false],
    [2, engine],
    'goOn',
    ['reopens', false],
  ])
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

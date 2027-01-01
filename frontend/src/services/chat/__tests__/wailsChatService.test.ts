import { expect, test } from 'vitest'
import type { ChatChange, ChatMessage } from '../../../types/chat/chat'
import {
  type ChatBindings,
  type ChatEventSource,
  createWailsChatService,
  type SentChatChange,
  type SentChatSnapshot,
} from '../wailsChatService'

const sentChat: SentChatSnapshot = {
  agent: 1,
  revision: 3,
  id: 'c1',
  title: 'Disk',
  turn: 'working',
  failure: null,
  context: { used: 48000, window: 200000 },
  items: null,
  waiting: null,
}

class FakeChatBindings implements ChatBindings {
  readonly calls: string[] = []
  signIn = 'signed_out'

  async CurrentChat() {
    return sentChat
  }

  async ChatSignIn() {
    return this.signIn
  }

  async ChatModels() {
    return [{ value: 'haiku', name: 'Haiku 5.5', note: '', efforts: null }]
  }

  async ChatSkills() {
    return null
  }

  async SendChatMessage({ text, hostId, directory, model, effort }: ChatMessage) {
    this.calls.push(`send ${text} ${hostId} ${directory} ${model} ${effort}`)
  }

  async TakeBackChatMessage(id: string) {
    this.calls.push(`takeBack ${id}`)
  }

  async SendChatMessageNow(id: string) {
    this.calls.push(`now ${id}`)
  }

  async StopChatAnswer() {
    this.calls.push('stop')
  }

  async StartNewChat() {
    return { ...sentChat, id: 'new' }
  }

  async EarlierChats() {
    return null
  }

  async OpenEarlierChat(id: string) {
    return { ...sentChat, id }
  }
  async OpenEarlierChatInstead(id: string) {
    return { ...sentChat, id }
  }

  async DeleteChat(id: string) {
    this.calls.push(`delete ${id}`)
    return sentChat
  }
}

class FakeChatEvents implements ChatEventSource {
  listener: ((event: { data: SentChatChange }) => void) | null = null

  On(_name: 'chat:changed', listener: (event: { data: SentChatChange }) => void) {
    this.listener = listener
    return () => {
      this.listener = null
    }
  }
}

function setUp() {
  const bindings = new FakeChatBindings()
  const events = new FakeChatEvents()
  return { bindings, events, service: createWailsChatService(bindings, events) }
}

test('passes every call to the backend', async () => {
  const { bindings, service } = setUp()
  const engine = { model: 'haiku', effort: 'low' }
  await service.send({
    text: 'hi',
    attachments: ['f1'],
    hostId: 'h1',
    directory: '/srv',
    sessionId: '',
    ...engine,
  })
  await service.takeBack('w1')
  await service.sendNow('w2')
  await service.stop()
  await service.remove('c9')
  expect(bindings.calls).toEqual([
    'send hi h1 /srv haiku low',
    'takeBack w1',
    'now w2',
    'stop',
    'delete c9',
  ])
  expect(await service.current()).toMatchObject({
    items: [],
    waiting: [],
    context: sentChat.context,
  })
  expect((await service.startNew()).id).toBe('new')
  expect((await service.open('c2')).id).toBe('c2')
  expect(await service.earlier()).toEqual([])
  expect((await service.models())[0]?.efforts).toEqual([])
})

test('reads whether the user is signed in, and doubts what it does not know', async () => {
  const { bindings, service } = setUp()
  expect(await service.signIn()).toBe('signed_out')
  bindings.signIn = 'galaxy'
  expect(await service.signIn()).toBe('unknown')
})

test('reads the changes and what a later backend may add to them', () => {
  const { events, service } = setUp()
  const heard: ChatChange[] = []
  const unsubscribe = service.onChanged((change) => heard.push(change))
  const attachments = [{ id: 'f1', name: 'a.heic', kind: 'photo', size: 3 }]
  const item = {
    position: 0,
    kind: 'song',
    state: 'odd',
    text: '',
    tool: '',
    engine: { model: '', effort: '' },
    sessionId: '',
    connectionId: '',
    database: '',
    attachments,
  }
  const failure = { kind: 'odd', detail: 'x' }
  events.listener?.({ data: { ...sentChat, turn: 'odd', failure, items: [item], growth: null } })
  expect(heard).toMatchObject([
    {
      turn: 'idle',
      failure: { kind: 'other', detail: 'x' },
      items: [
        {
          kind: 'tool',
          state: 'unfinished',
          exitCode: null,
          rowCount: null,
          attachments: [{ name: 'a.heic', kind: 'text' }],
        },
      ],
    },
  ])
  unsubscribe()
  expect(events.listener).toBeNull()
})

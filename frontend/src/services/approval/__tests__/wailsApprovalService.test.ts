import { expect, test } from 'vitest'
import type { ApprovalTimeout } from '../../../types/approval/approval'
import type { SentComparison } from '../../linediff/readComparison'
import type { SentFolder } from '../readFolderToCopy'
import {
  type ApprovalBindings,
  type ApprovalEventPayloads,
  type ApprovalEventSource,
  type BackendApproval,
  createWailsApprovalService,
  type SentScreen,
} from '../wailsApprovalService'

class FakeApprovalBindings implements ApprovalBindings {
  waiting: BackendApproval[] | null = null
  readonly answers: string[][] = []
  minutes = 5
  notices = true

  async ListApprovals(): Promise<BackendApproval[] | null> {
    return this.waiting
  }

  async ApprovalChanges(): Promise<SentComparison> {
    const diff = { added: 0, removed: 0, hunks: null, skipped: 3, omitted: 0 }
    return { outcome: 'lines', beforeSize: 1, afterSize: 1, diff }
  }

  async ApprovalFolder(): Promise<SentFolder> {
    const leftOut = [{ name: 'a', reason: 'eaten' }]
    return { overwritten: null, created: null, newFolders: null, unchanged: null, leftOut }
  }

  async ApprovalFolderFile(id: string, place: number): Promise<SentComparison> {
    this.answers.push(['file', id, String(place)])
    return this.ApprovalChanges()
  }

  async ApprovalScreen(): Promise<SentScreen> {
    const cursor = { cursorRow: 1, cursorColumn: 1, cursorText: '' }
    return { columns: 80, rows: [null], marked: null, isLive: false, version: 1, ...cursor }
  }

  async ApproveScreen(id: string, version: number): Promise<void> {
    this.answers.push(['screen', id, String(version)])
  }

  async ApproveOnce(id: string): Promise<void> {
    this.answers.push(['once', id])
  }

  async AlwaysAllow(id: string): Promise<void> {
    this.answers.push(['always', id])
  }

  async DenyRequest(id: string, message: string): Promise<void> {
    this.answers.push(['deny', id, message])
  }

  async ApprovalTimeout(): Promise<ApprovalTimeout> {
    return { minutes: this.minutes, min: 1, max: 60 }
  }

  async SetApprovalTimeout(minutes: number): Promise<void> {
    this.minutes = minutes
  }

  async ApprovalNotices(): Promise<boolean> {
    return this.notices
  }

  async SetApprovalNotices(isEnabled: boolean): Promise<void> {
    this.notices = isEnabled
  }
}

type Listener = (event: { data: ApprovalEventPayloads[keyof ApprovalEventPayloads] }) => void

class FakeApprovalEvents implements ApprovalEventSource {
  private readonly listeners = new Map<string, Listener>()

  On(name: string, listener: Listener | ((event: never) => void)): () => void {
    this.listeners.set(name, listener as Listener)
    return () => this.listeners.delete(name)
  }

  emit<Name extends keyof ApprovalEventPayloads>(name: Name, data: ApprovalEventPayloads[Name]) {
    this.listeners.get(name)?.({ data })
  }
}

const parts = [{ text: 'ls', escaped: false }]
const flags = { returnsTerminal: true, isApproved: false, mayVary: false }
const shown = { hasChanges: true, hasScreen: false, database: null, client: '' }
const plain = { reason: '', noAlways: null, ...flags, ...shown }
const sent = { id: 'r', kind: 'command', sessionId: 's', parts, ...plain }

test('reads what a request does to a file', async () => {
  const service = createWailsApprovalService(new FakeApprovalBindings(), new FakeApprovalEvents())
  expect((await service.readChanges('r')).diff.hunks).toEqual([])
})

test('reads the screen beside a request, and approves that one', async () => {
  const bindings = new FakeApprovalBindings()
  const service = createWailsApprovalService(bindings, new FakeApprovalEvents())
  expect(await service.readScreen('r')).toMatchObject({ rows: [[]], marked: [], version: 1 })
  await service.approveScreen('r', 3)
  expect(bindings.answers).toEqual([['screen', 'r', '3']])
})

test('lists and answers requests', async () => {
  const bindings = new FakeApprovalBindings()
  const service = createWailsApprovalService(bindings, new FakeApprovalEvents())
  expect(await service.listRequests()).toEqual([])
  bindings.waiting = [sent, { ...sent, id: 'empty', parts: null }]
  expect(await service.listRequests()).toEqual([sent, { ...sent, id: 'empty', parts: [] }])
  await service.approveOnce('r')
  await service.alwaysAllow('r')
  await service.deny('r', 'not now')
  expect(bindings.answers).toEqual([
    ['once', 'r'],
    ['always', 'r'],
    ['deny', 'r', 'not now'],
  ])
})

test('passes on the reasons this window can explain', async () => {
  const bindings = new FakeApprovalBindings()
  const service = createWailsApprovalService(bindings, new FakeApprovalEvents())
  const known = [
    'hidden_command',
    'sudo_ticket_left',
    'sudo_not_alone',
    'sudo_not_alone_ticket_left',
    'input_sudo_unlocked',
    'input_line_edited',
    'input_hidden_command',
  ]
  const reasons = [...known, 'new_reason', '']
  bindings.waiting = reasons.map((reason) => ({ ...sent, reason }))
  const listed = await service.listRequests()
  expect(listed.map(({ reason }) => reason)).toEqual([...known, '', ''])
})

test('says why a request cannot be always allowed, with or without params', async () => {
  const bindings = new FakeApprovalBindings()
  const service = createWailsApprovalService(bindings, new FakeApprovalEvents())
  const plain = { code: 'policy.line_not_plain', detail: 'x' }
  bindings.waiting = [
    { ...sent, noAlways: plain },
    { ...sent, noAlways: { ...plain, params: { value: '3' } } },
  ]
  const listed = await service.listRequests()
  expect(listed.map(({ noAlways }) => noAlways)).toEqual([
    { ...plain, params: {} },
    { ...plain, params: { value: '3' } },
  ])
})

test('reads and saves how long requests wait', async () => {
  const service = createWailsApprovalService(new FakeApprovalBindings(), new FakeApprovalEvents())
  await service.saveTimeout(10)
  expect(await service.readTimeout()).toEqual({ minutes: 10, min: 1, max: 60 })
})

test('reports requests and their end until unsubscribed', () => {
  const events = new FakeApprovalEvents()
  const service = createWailsApprovalService(new FakeApprovalBindings(), events)
  const heard: unknown[] = []
  const stops = [
    service.onAsked((request) => heard.push(request)),
    service.onSettled((id) => heard.push(id)),
  ]
  events.emit('approval:asked', sent)
  events.emit('approval:settled', { id: 'r' })
  for (const stop of stops) stop()
  events.emit('approval:asked', sent)
  events.emit('approval:settled', { id: 'r' })
  expect(heard).toEqual([sent, 'r'])
})

test('reads and saves whether the desktop tells of a request', async () => {
  const service = createWailsApprovalService(new FakeApprovalBindings(), new FakeApprovalEvents())
  expect(await service.readNotices()).toBe(true)
  await service.saveNotices(false)
  expect(await service.readNotices()).toBe(false)
})

test('reads a folder without lists, and one of its files', async () => {
  const bindings = new FakeApprovalBindings()
  const service = createWailsApprovalService(bindings, new FakeApprovalEvents())
  expect(await service.readFolder('r')).toEqual({
    overwritten: [],
    created: [],
    newFolders: [],
    unchanged: [],
    leftOut: [{ name: 'a', reason: 'unreadable' }],
  })
  expect((await service.readFolderFile('r', 3)).diff.hunks).toEqual([])
  expect(bindings.answers).toEqual([['file', 'r', '3']])
})

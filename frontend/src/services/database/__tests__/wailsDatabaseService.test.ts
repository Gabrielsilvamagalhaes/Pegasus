import { expect, test } from 'vitest'
import { createWailsDatabaseService, type DatabaseBindings } from '../wailsDatabaseService'
import { connection, ordersShape } from './databaseFixtures'

const table = { database: 'shop', name: 'orders' }
const all = { column: '', comparison: 'is', value: '', sortBy: '', descending: false } as const
const query = { text: 'SELECT 1', database: '', limit: 0, onlyLast: false, isConfirmed: false }

/** Answers every call with what `answers` has for it, and keeps what it was given. */
function fakeBindings(answers: Partial<Record<keyof DatabaseBindings, unknown>>) {
  const calls: unknown[][] = []
  const bindings = new Proxy({} as DatabaseBindings, {
    get:
      (_, name: string) =>
      async (...given: unknown[]) => {
        calls.push([name, ...given])
        return answers[name as keyof DatabaseBindings]
      },
  })
  return { bindings, calls }
}

class FakeDatabaseEvents {
  listener: ((event: { data: { connectionId: string } }) => void) | null = null
  On(_: string, listener: (event: { data: { connectionId: string } }) => void): () => void {
    this.listener = listener
    return () => {
      this.listener = null
    }
  }
}

test('reads the empty lists of Go, which are null', async () => {
  const { bindings } = fakeBindings({
    ListDatabaseConnections: null,
    DatabaseTables: null,
    PreviewTableChanges: null,
    DatabaseTable: {
      ...ordersShape(),
      columns: null,
      indexes: [{ name: 'a', columns: null }],
      key: null,
    },
    TableRows: { rows: null, hasMore: false },
    RunDatabaseQuery: { columns: null, rows: [null], changed: 2 },
    ConnectDatabase: {
      server: { product: 'MySQL', version: '8' },
      databases: null,
      passwordProblem: null,
    },
  })
  const service = createWailsDatabaseService(bindings, new FakeDatabaseEvents())
  expect(await service.list()).toEqual([])
  expect(await service.tables('c', 'shop')).toEqual([])
  expect(await service.preview('c', table, [])).toEqual([])
  expect(await service.shape('c', table)).toMatchObject({ columns: [], key: [] })
  expect((await service.shape('c', table)).indexes).toEqual([{ name: 'a', columns: [] }])
  expect(await service.rows('c', table, all, 0)).toEqual({ rows: [], hasMore: false })
  expect(await service.run('c', 'q', query)).toEqual({ columns: [], rows: [[]], changed: 2 })
  expect((await service.connect('c', null, false)).databases).toEqual([])
})

test('sends an empty ID for a connection that is new', async () => {
  const { bindings, calls } = fakeBindings({ SaveDatabaseConnection: connection() })
  const service = createWailsDatabaseService(bindings, new FakeDatabaseEvents())
  await service.save(null, connection(), true)
  await service.test(null, connection(), 'x')
  await service.save('c-1', connection(), false)
  expect(calls.map(([name, id]) => [name, id])).toEqual([
    ['SaveDatabaseConnection', ''],
    ['TestDatabaseConnection', ''],
    ['SaveDatabaseConnection', 'c-1'],
  ])
})

test('says why the keyring did not take the password', async () => {
  const passwordProblem = { code: 'credentials.no_keyring', detail: 'no bus' }
  const { bindings } = fakeBindings({
    ConnectDatabase: {
      server: { product: 'MySQL', version: '8' },
      databases: ['a'],
      passwordProblem,
    },
  })
  const service = createWailsDatabaseService(bindings, new FakeDatabaseEvents())
  const opened = await service.connect('c', 'x', true)
  expect(opened.passwordProblem).toEqual({ ...passwordProblem, params: {} })
})

test('passes the other calls on as they are', async () => {
  const { bindings, calls } = fakeBindings({ CountTableRows: 12, ChooseDatabaseCertificate: '/ca' })
  const service = createWailsDatabaseService(bindings, new FakeDatabaseEvents())
  expect([await service.countRows('c', table, all), await service.chooseCertificate()]).toEqual([
    12,
    '/ca',
  ])
  await service.delete('c')
  await service.setReadOnly('c', true)
  await service.disconnect('c')
  await service.createStatement('c', table)
  await service.apply('c', table, [])
  await service.saveRows('c', table, all, 'json')
  await service.stop('c', 'q')
  await service.closeTab('c', 'q')
  await service.saveResult('c', 'q', query, 'csv')
  expect(calls.slice(2)).toEqual([
    ['DeleteDatabaseConnection', 'c'],
    ['SetDatabaseReadOnly', 'c', true],
    ['DisconnectDatabase', 'c'],
    ['TableCreateStatement', 'c', table],
    ['ApplyTableChanges', 'c', table, []],
    ['SaveTableRows', 'c', table, all, 'json'],
    ['StopDatabaseQuery', 'c', 'q'],
    ['CloseDatabaseQuery', 'c', 'q'],
    ['SaveQueryRows', 'c', 'q', query, 'csv'],
  ])
})

test('tells of a connection that ended, until nobody listens', () => {
  const events = new FakeDatabaseEvents()
  const service = createWailsDatabaseService(fakeBindings({}).bindings, events)
  const ended: string[] = []
  const stop = service.onEnded((id) => ended.push(id))
  events.listener?.({ data: { connectionId: 'c' } })
  stop()
  expect([ended, events.listener]).toEqual([['c'], null])
})

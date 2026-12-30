import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { readCallFailure } from '../../../services/callFailure'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { FakeDatabaseService } from '../../../services/database/__tests__/FakeDatabaseService'
import { useDatabaseFailureText } from '../useDatabaseFailureText'
import { useDatabasePlace } from '../useDatabasePlace'
import { inDatabases } from './openedDatabase'

const explained = (kind: string, params = {}, isApplying = false) => {
  const failure = readCallFailure(databaseError(kind, params))
  const { made } = inDatabases(new FakeDatabaseService(), useDatabaseFailureText)
  return made(failure, connection(), isApplying)
}

describe('useDatabaseFailureText', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('names the address that does not answer', () => {
    expect(explained('unreachable', { address: 'db:3306' }).title).toBe(
      'Nothing answers at db:3306',
    )
  })

  it('shows the words and the number of MySQL, the number once', () => {
    const said = explained('refused', { message: 'No such table', code: '1146' })

    expect(said).toEqual({ title: 'MySQL error 1146', text: 'No such table', code: '' })
  })

  it('names the statement of a script that failed', () => {
    const params = { message: 'No', code: '1', statement: '2', statements: '3' }

    expect(explained('refused', params).text).toBe(
      'No It is statement 2 of 3. Those before it ran.',
    )
  })

  it('says that nothing was applied, and still the number', () => {
    const said = explained('refused', { message: 'No', code: '1364' }, true)

    expect(said).toMatchObject({ title: 'Nothing was applied', code: 'MySQL error 1364' })
  })

  it('keeps the title of a row that changed', () => {
    const said = explained('row_changed', { row: '4', table: 'orders' }, true)

    expect(said.title).toBe('Row 4 of orders changed since you opened it')
  })
})

describe('useDatabasePlace', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('says how a database is reached', () => {
    const { made } = inDatabases(new FakeDatabaseService(), useDatabasePlace)

    expect(made.detailOf(connection())).toBe('MySQL, direct')
    expect(made.serverOf(connection())).toBe('db.example.com')
    const gone = connection({ reach: 'server', hostId: 'gone' })
    expect(made.detailOf(gone)).toBe('MySQL, its server was deleted')
  })
})

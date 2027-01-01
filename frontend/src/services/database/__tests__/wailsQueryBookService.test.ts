import { expect, test } from 'vitest'
import { createWailsQueryBookService, type QueryBookBindings } from '../wailsQueryBookService'
import { rememberedRun, savedQuery } from './FakeQueryBookService'

/** Keeps what it was given, and answers the lists with `null` as Go has an empty one. */
class FakeQueryBookBindings implements QueryBookBindings {
  readonly calls: unknown[][] = []
  SavedQueries = async (...given: unknown[]) => this.took('SavedQueries', given, null)
  SaveQuery = async (...given: unknown[]) => this.took('SaveQuery', given, savedQuery())
  DeleteSavedQuery = async (...given: unknown[]) => this.took('DeleteSavedQuery', given, undefined)
  QueryHistory = async (...given: unknown[]) => this.took('QueryHistory', given, null)
  RemoveQueryRun = async (...given: unknown[]) => this.took('RemoveQueryRun', given, undefined)
  ForgetQueryHistory = async (...given: unknown[]) =>
    this.took('ForgetQueryHistory', given, undefined)

  private took<T>(name: string, given: unknown[], answer: T): T {
    this.calls.push([name, ...given])
    return answer
  }
}

test('reads the empty lists of Go, which are null', async () => {
  const service = createWailsQueryBookService(new FakeQueryBookBindings())
  expect([await service.saved('c'), await service.history('c')]).toEqual([[], []])
})

test('gives every call to the backend, and a new query without an ID', async () => {
  const bindings = new FakeQueryBookBindings()
  const service = createWailsQueryBookService(bindings)
  const { id, ...details } = savedQuery()
  expect(await service.save('c', null, details)).toEqual(savedQuery())
  await service.save('c', id, details)
  await service.delete(id)
  await service.removeRun('c', rememberedRun().id)
  await service.forgetHistory('c')
  expect(bindings.calls).toEqual([
    ['SaveQuery', 'c', '', details],
    ['SaveQuery', 'c', 's-1', details],
    ['DeleteSavedQuery', 's-1'],
    ['RemoveQueryRun', 'c', 1],
    ['ForgetQueryHistory', 'c'],
  ])
})

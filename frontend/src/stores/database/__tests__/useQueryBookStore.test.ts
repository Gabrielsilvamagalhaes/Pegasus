import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { openedDatabase } from '../../../composables/database/__tests__/openedDatabase'
import { connection } from '../../../services/database/__tests__/databaseFixtures'
import { savedQuery } from '../../../services/database/__tests__/FakeQueryBookService'
import { shownRuns, useQueryBookStore } from '../useQueryBookStore'

describe('useQueryBookStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('tells a saved query with changes from one without, until it is deleted', async () => {
    const { link, openQuery } = await openedDatabase([connection()])
    const book = useQueryBookStore()
    book.saved = { 'c-1': { items: [savedQuery()], failure: null } }
    const query = openQuery()
    expect([book.savedOf('c-1', query), book.isEdited('c-1', query)]).toEqual([null, false])

    Object.assign(query, { savedId: 's-1', text: 'SELECT 1' })
    expect(book.savedOf('c-1', query)?.name).toBe('Best customers')
    expect(book.editedCount(link)).toBe(0)
    query.text = 'SELECT 2'
    expect(book.editedCount(link)).toBe(1)

    book.saved = { 'c-1': { items: [], failure: null } }
    expect([book.savedOf('c-1', query), book.editedCount(link)]).toEqual([null, 0])
  })

  it('opens the history at its start', () => {
    const book = useQueryBookStore()
    book.toggleHistory()
    Object.assign(book.sight, { search: 'orders', limit: 300, top: 90 })

    book.toggleHistory()
    book.toggleHistory()

    expect(book.isHistoryShown).toBe(true)
    expect(book.sight).toEqual({ search: '', limit: shownRuns, top: 0 })
  })
})

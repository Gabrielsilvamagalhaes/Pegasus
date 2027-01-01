import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection } from '../../../services/database/__tests__/databaseFixtures'
import {
  FakeQueryBookService,
  queryBookError,
  rememberedRun,
} from '../../../services/database/__tests__/FakeQueryBookService'
import type { RememberedRun } from '../../../types/database/queryBook'
import { mountDatabases } from './mountDatabases'

const runs = [
  rememberedRun({ id: 4, text: 'SELECT  name', amount: 1000, hasMore: true, milliseconds: 38 }),
  rememberedRun({ id: 3, text: 'DELETE FROM a WHERE b', outcome: 'changed', amount: 2, times: 4 }),
  rememberedRun({ id: 2, text: 'SELECT x', outcome: 'failed', message: "Unknown column 'x'" }),
  rememberedRun({ id: 1, text: 'SELECT 9', outcome: 'stopped' }),
].map((run) => ({ ...run, ranAt: Date.now() }))

async function openedHistory(ran: RememberedRun[] = runs) {
  const book = new FakeQueryBookService()
  book.runs = ran
  const databases = await mountDatabases([connection()], undefined, book)
  await databases.click('open-connection')
  await databases.click('add-query')
  await databases.click('toggle-history')
  const { wrapper } = databases
  const texts = () => wrapper.findAll('[name=open-run]').map((entry) => entry.text())
  const tabs = () => wrapper.findAll('[name=show-document]').map((tab) => tab.text())
  const search = (typed: string) => wrapper.get('[name=search-history]').setValue(typed)
  return { ...databases, texts, tabs, search }
}

describe('the query history', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('shows what ran and how it ended', async () => {
    const { wrapper } = await openedHistory()

    expect(wrapper.findAll('.outcome').map((outcome) => outcome.text())).toEqual([
      '1,000+ rows in 38 ms',
      '2 rows changed in 4 ms',
      "Unknown column 'x'",
      'You stopped it',
    ])
    expect(wrapper.get('[data-run="3"]').text()).toContain('4 times')
    expect(wrapper.get('aside h3').text()).toBe('Today')
    expect(wrapper.get('[name=open-run] .w-6').text()).toBe('SELECT')
  })

  it('opens a query in a tab and does not run it', async () => {
    const { service, editors, click, tabs, search, wrapper } = await openedHistory()
    await search('delete')

    await click('open-run')
    expect(tabs()).toEqual(['Query 1'])
    await click('open-run')

    expect(tabs()).toHaveLength(2)
    expect(editors.at(-1)?.options.text).toBe('DELETE FROM a WHERE b')
    expect(service.given('run')).toEqual([])
    const field = wrapper.get<HTMLInputElement>('[name=search-history]')
    expect(field.element.value).toBe('delete')
  })

  it('reads itself again after a query ran', async () => {
    const { book, editors, click, texts } = await openedHistory([])
    expect(texts()).toEqual([])
    editors[0]?.write('SELECT 5')
    book.runs = [rememberedRun({ text: 'SELECT 5' })]
    await flushPromises()

    await click('run-query')

    expect(texts()).toEqual(['SELECT 5'])
  })

  it('finds a query, and says when there is none', async () => {
    const { texts, search, wrapper } = await openedHistory()
    await search('COLUMN')
    expect(texts()).toEqual(['SELECT x'])

    await search('nothing like it')

    expect(wrapper.get('.entries').text()).toBe('No query matches.')
  })

  it('saves a query without a tab of its own', async () => {
    const { book, wrapper, click, tabs } = await openedHistory()
    await click('save-run')
    await wrapper.get('[name=saved-query-name]').setValue('Names')

    await wrapper.get('dialog[open] form').trigger('submit')
    await flushPromises()

    expect(book.queries).toMatchObject([{ name: 'Names', text: 'SELECT  name', database: 'shop' }])
    expect(tabs()).toEqual(['Query 1'])
  })

  it('forgets one query, and all of them once the user agreed', async () => {
    const { book, click, texts, wrapper, has } = await openedHistory()
    await click('remove-run')
    expect(texts()).toHaveLength(3)
    await click('forget-history')
    expect(wrapper.get('dialog[open]').text()).toContain('Forget the history of storefront?')
    expect(book.runs).toHaveLength(3)

    await click('lose-queries')

    expect(book.runs).toEqual([])
    expect(wrapper.get('.entries').text()).toBe('The queries you run show here.')
    expect(has('forget-history')).toBe(false)
  })

  it('shows a long history in parts', async () => {
    const long = Array.from({ length: 130 }, (_, id) => rememberedRun({ id, text: `SELECT ${id}` }))
    const { click, texts, wrapper, has } = await openedHistory(long)
    expect(texts()).toHaveLength(100)
    expect(wrapper.get('[name=more-history]').text()).toBe('Show 30 more')

    await click('more-history')

    expect(texts()).toHaveLength(130)
    expect(has('more-history')).toBe(false)
  })

  it('says why it could not be read, and stays as it was', async () => {
    const { book, click, texts, wrapper } = await openedHistory()
    book.errors.removeRun = queryBookError('storage', 'disk full')

    await click('remove-run')

    expect(wrapper.get('aside [role=alert]').text()).toContain('disk full')
    expect(texts()).toHaveLength(4)
  })

  it('is closed from the panel', async () => {
    const { click, has } = await openedHistory()
    await click('close-history')
    expect(has('search-history')).toBe(false)
  })
})

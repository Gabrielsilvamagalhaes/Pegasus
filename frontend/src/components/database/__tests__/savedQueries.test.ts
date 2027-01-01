import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection } from '../../../services/database/__tests__/databaseFixtures'
import {
  FakeQueryBookService,
  queryBookError,
  savedQuery,
} from '../../../services/database/__tests__/FakeQueryBookService'
import type { SavedQuery } from '../../../types/database/queryBook'
import { mountDatabases } from './mountDatabases'

async function opened(queries: SavedQuery[] = []) {
  const book = new FakeQueryBookService(queries)
  const databases = await mountDatabases([connection()], undefined, book)
  await databases.click('open-connection')
  const { wrapper, editors } = databases
  const write = async (text: string) => {
    editors.findLast(({ options }) => !options.isReadOnly)?.write(text)
    await flushPromises()
  }
  const press = async () => {
    editors.findLast(({ options }) => !options.isReadOnly)?.options.onSave()
    await flushPromises()
  }
  const giveName = async (name: string) => {
    await wrapper.get('[name=saved-query-name]').setValue(name)
    await wrapper.get('dialog[open] form').trigger('submit')
    await flushPromises()
  }
  const names = () => wrapper.findAll('[name=open-saved-query]').map((row) => row.text())
  const tabs = () => wrapper.findAll('[name=show-document]').map((tab) => tab.text())
  const dialog = () => wrapper.find('dialog[open]')
  const notice = () => wrapper.get('footer').text()
  return { ...databases, write, press, giveName, names, tabs, dialog, notice }
}

describe('saved queries', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('say that there is none yet, and cannot take a blank one', async () => {
    const { wrapper, click, press, dialog } = await opened()
    expect(wrapper.text()).toContain('None yet. Save one from a query tab.')

    await click('add-query')
    await press()

    expect(wrapper.get('[name=save-query]').attributes('disabled')).toBeDefined()
    expect(dialog().exists()).toBe(false)
  })

  it('take the query of a tab, which has its name from then on', async () => {
    const { book, click, write, giveName, names, tabs, has, notice } = await opened()
    await click('add-query')
    await write('SELECT 7')
    await click('save-query')

    await giveName('Sevens')

    expect(book.queries).toEqual([
      { id: 'new-Sevens', name: 'Sevens', text: 'SELECT 7', database: 'shop', inAll: false },
    ])
    expect([names(), tabs()]).toEqual([['Sevens'], ['Sevens']])
    expect(notice()).toContain('Saved Sevens.')
    expect(has('save-query')).toBe(false)
  })

  it('open in a tab once, and do not run', async () => {
    const { service, click, tabs, editors, wrapper } = await opened([savedQuery()])
    await click('add-query')

    await click('open-saved-query')
    await click('open-saved-query')

    expect(tabs()).toEqual(['Best customers'])
    expect(editors.at(-1)?.options.text).toBe('SELECT 1')
    expect(wrapper.get('[name=open-saved-query]').attributes('aria-current')).toBe('true')
    expect(service.given('run')).toEqual([])
  })

  it('take changes with Ctrl+S, and mark the tab until then', async () => {
    const { book, wrapper, click, write, press } = await opened([savedQuery()])
    await click('open-saved-query')
    await write('SELECT 2')
    expect(wrapper.find('.dot').attributes('title')).toBe('Has changes that are not saved')

    await press()

    expect(book.queries[0]?.text).toBe('SELECT 2')
    expect(wrapper.find('.dot').exists()).toBe(false)
  })

  it('can be copied under another name', async () => {
    const { book, click, write, giveName, tabs } = await opened([savedQuery()])
    await click('open-saved-query')
    await write('SELECT 2')
    await click('save-query-copy')

    await giveName('Another')

    expect(book.queries.map(({ name, text }) => [name, text])).toEqual([
      ['Best customers', 'SELECT 1'],
      ['Another', 'SELECT 2'],
    ])
    expect(tabs()).toEqual(['Another'])
  })

  it('refuse a name that is taken, and say what else went wrong', async () => {
    const { book, wrapper, click, write, giveName, dialog } = await opened([savedQuery()])
    await click('add-query')
    await write('SELECT 2')
    await click('save-query')
    await giveName('best CUSTOMERS')
    expect(wrapper.get('dialog[open] [role=alert]').text()).toBe(
      'There is already a saved query with this name.',
    )
    expect(book.queries).toHaveLength(1)

    book.errors.save = queryBookError('storage', 'disk full')
    await giveName('Other')

    expect(dialog().text()).toContain('disk full')
  })

  it('get another name and place from the sidebar', async () => {
    const { book, wrapper, click, giveName, dialog } = await opened([savedQuery()])
    await click('edit-saved-query')
    expect(dialog().text()).toContain('Edit saved query')
    await wrapper.findAll('[name=saved-query-place]')[1]?.setValue()

    await giveName('Renamed')

    expect(book.queries).toEqual([savedQuery({ name: 'Renamed', inAll: true })])
    expect(wrapper.find('[aria-label="In all connections"]').exists()).toBe(true)
  })

  it('leave their text in the tab when they are deleted', async () => {
    const { book, click, names, tabs, dialog, has } = await opened([savedQuery()])
    await click('open-saved-query')
    await click('delete-saved-query')
    expect(dialog().text()).toContain('Delete Best customers?')

    await click('lose-queries')

    expect(book.queries).toEqual([])
    expect([names(), tabs()]).toEqual([[], ['Query 1']])
    expect(has('save-query')).toBe(true)
  })

  it('ask before a change is lost with the tab', async () => {
    const { book, click, write, tabs, dialog } = await opened([savedQuery()])
    await click('open-saved-query')
    await write('SELECT 2')
    await click('close-document')
    expect(dialog().text()).toContain('Save changes to Best customers?')
    await click('keep-queries')
    expect(tabs()).toEqual(['Best customers'])

    await click('close-document')
    await click('save-and-close')

    expect(tabs()).toEqual([])
    expect(book.queries[0]?.text).toBe('SELECT 2')
  })

  it('can lose a change with the tab, and with the connection', async () => {
    const { book, click, write, tabs, dialog, service } = await opened([savedQuery()])
    await click('open-saved-query')
    await write('SELECT 2')
    await click('close-document')
    await click('lose-queries')
    expect(tabs()).toEqual([])

    await click('open-saved-query')
    await write('SELECT 3')
    await click('disconnect')
    expect(dialog().text()).toContain('1 saved query has a change that is not saved.')
    await click('lose-changes')

    expect(service.given('disconnect')).toHaveLength(1)
    expect(book.queries[0]?.text).toBe('SELECT 1')
  })

  it('are counted before their connection is deleted', async () => {
    const queries = ['a', 'b', 'c'].map((id) => savedQuery({ id, name: id, inAll: id === 'c' }))
    const { click, dialog } = await opened(queries)
    await click('edit-connection')

    await click('delete-database')

    expect(dialog().text()).toContain('its history and its 2 saved queries.')
  })

  it('say why they could not be read', async () => {
    const book = new FakeQueryBookService()
    book.errors.saved = queryBookError('storage', 'disk full')
    const { wrapper, click } = await mountDatabases([connection()], undefined, book)

    await click('open-connection')

    expect(wrapper.get('.databases .failure').text()).toContain('disk full')
  })
})

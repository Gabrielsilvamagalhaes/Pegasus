import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  connection,
  databaseError,
  orderRows,
} from '../../../services/database/__tests__/databaseFixtures'
import { mountDatabases } from './mountDatabases'

async function openedQuery(text = 'SELECT 1') {
  const databases = await mountDatabases([connection()])
  await databases.click('open-connection')
  await databases.click('add-query')
  const editor = databases.editors[0]
  if (!editor) throw new Error('no editor was opened')
  editor.write(text)
  await flushPromises()
  return { ...databases, editor }
}

describe('a query', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('runs and shows its rows', async () => {
    const { wrapper, cellAt, click } = await openedQuery()

    await click('run-query')

    expect(cellAt(0, 0).text()).toBe('1')
    expect(wrapper.get('.summary').text()).toBe('1 row in 4 ms')
  })

  it('runs what is selected with the keys of the editor', async () => {
    const { editor, service } = await openedQuery('SELECT 1; SELECT 2')
    editor.selected = 'SELECT 2'

    editor.options.onRun()
    await flushPromises()

    expect(service.given('run')[0]?.[2]).toMatchObject({ text: 'SELECT 2' })
  })

  it('asks before it reaches every row', async () => {
    const { wrapper, service, click } = await openedQuery('DELETE FROM orders')
    const params = { verb: 'DELETE', table: 'orders', rows: '1500' }
    service.errors.run = databaseError('every_row', params)
    await click('run-query')
    expect(wrapper.get('dialog[open]').text()).toContain('Delete every row of orders?')
    expect(wrapper.get('[name=confirm-every-row]').text()).toBe('Delete 1,500 rows')

    await click('cancel-every-row')

    expect(wrapper.find('dialog[open]').exists()).toBe(false)
    expect(service.given('run')).toHaveLength(1)
  })

  it('says how many rows it changed, and offers no file for that', async () => {
    const { wrapper, service, click } = await openedQuery('UPDATE orders SET note = 1 WHERE id = 1')
    const nothing = { columns: [], rows: [], canRepeat: false }
    service.result = { ...service.result, ...nothing, changed: 2 }

    await click('run-query')

    expect(wrapper.get('.summary').text()).toBe('2 rows changed in 4 ms.')
    expect(wrapper.get('[name=save-result]').attributes('disabled')).toBeDefined()
  })

  it('loads more of a long result, and saves all of it', async () => {
    const { wrapper, service, click } = await openedQuery('SELECT * FROM orders')
    const columns = ['id', 'customer_id', 'status', 'note'].map((name) => ({
      name,
      kind: 'text' as const,
    }))
    service.result = { ...service.result, columns, rows: orderRows(1000), hasMore: true }
    await click('run-query')
    expect(wrapper.text()).toContain('Showing the first 1,000 rows')

    await click('load-more')
    await click('save-all')
    await click('save-all-json')

    expect(service.given('run').at(-1)?.[2]).toMatchObject({ limit: 2000 })
    expect(service.given('saveResult').map((given) => given[3])).toEqual(['json'])
    expect(wrapper.get('footer').text()).toContain('Saved query.json.')
  })

  it('can be stopped', async () => {
    const { wrapper, service, click } = await openedQuery('SELECT sleep(9)')
    const release = service.hold('run')
    service.errors.run = databaseError('stopped')
    await click('run-query')

    await click('stop-query')
    release()
    await flushPromises()

    expect(service.given('stop')).toHaveLength(1)
    expect(wrapper.text()).toContain('You stopped the query.')
  })

  it('shows what MySQL says is wrong', async () => {
    const { wrapper, service, click } = await openedQuery('SELECT * FROM nothing')
    service.errors.run = databaseError('refused', { message: 'No such table', code: '1146' })

    await click('run-query')

    expect(wrapper.get('[role=alert]').text()).toBe('MySQL error 1146No such table')
  })
})

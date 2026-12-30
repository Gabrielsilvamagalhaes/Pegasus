import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { useQueryOutput } from '../useQueryOutput'
import { useTableOutput } from '../useTableOutput'
import { inDatabases, openedDatabase } from './openedDatabase'

async function openedOutput() {
  const opened = await openedDatabase([connection()])
  const { link, service } = opened
  const table = await opened.openOrders()
  const query = opened.openQuery()
  const { made, clipboard } = inDatabases(service, () => ({
    tableOutput: useTableOutput(service, link, table),
    queryOutput: useQueryOutput(service, link, query),
  }))
  return { ...made, clipboard, link, query, service, table }
}

describe('useTableOutput and useQueryOutput', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('saves the rows of the filter and says so', async () => {
    const { link, service, table, tableOutput } = await openedOutput()
    table.selection = { ...table.selection, column: 'status', value: 'paid' }

    await tableOutput.saveRows('json')

    expect(service.given('saveRows')[0]?.[2]).toMatchObject({ column: 'status', value: 'paid' })
    expect(service.given('saveRows')[0]?.[3]).toBe('json')
    expect(link.notice).toBe('Saved orders.json.')
  })

  it('says nothing when the user chose no place, and why when it failed', async () => {
    const { link, service, tableOutput } = await openedOutput()
    service.isPlaceChosen = false
    await tableOutput.saveRows('json')
    expect(link.notice).toBe('')
    service.errors.saveRows = databaseError('stopped')

    await tableOutput.saveRows('json')

    expect(link.notice).toBe('It was stopped.')
  })

  it('copies the statement that makes the table', async () => {
    const { clipboard, link, tableOutput } = await openedOutput()

    await tableOutput.copyCreateStatement()

    expect(clipboard.text).toBe('CREATE TABLE `orders` ()')
    expect(link.notice).toBe('Copied.')
  })

  it('saves the result of what ran last, whatever was typed since', async () => {
    const { query, queryOutput, service } = await openedOutput()
    Object.assign(query, { ran: 'SELECT 1', text: 'SELECT 2' })

    await queryOutput.saveResult('csv')

    expect(service.given('saveResult')[0]?.[2]).toMatchObject({ text: 'SELECT 1', onlyLast: true })
  })
})

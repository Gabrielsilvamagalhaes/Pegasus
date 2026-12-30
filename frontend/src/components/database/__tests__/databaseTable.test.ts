import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  connection,
  databaseError,
  orderRows,
  ordersShape,
} from '../../../services/database/__tests__/databaseFixtures'
import { chooseOption } from '../../dropdown/__tests__/dropdownInTests'
import { mountDatabases } from './mountDatabases'

const customer = 1
const status = 2
const note = 3

async function openedOrders() {
  const databases = await mountDatabases([connection()])
  await databases.openOrders()
  return databases
}

describe('an open table', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows its rows, NULL as such, and how many there are', async () => {
    const { wrapper, cellAt } = await openedOrders()

    expect(cellAt(0, note).text()).toBe('Note 1')
    expect(cellAt(1, note).text()).toBe('NULL')
    expect(wrapper.get('footer').text()).toContain('1 to 3 of 3 rows')
  })

  it('sorts up, down and not at all', async () => {
    const { wrapper, service } = await openedOrders()
    const heading = wrapper.get('[data-column=status]')

    for (let clicks = 0; clicks < 3; clicks++) {
      await heading.trigger('click')
      await flushPromises()
    }

    const asked = service.given('rows').map(([, , selection]) => selection)
    expect(asked.slice(1)).toMatchObject([
      { sortBy: 'status', descending: false },
      { sortBy: 'status', descending: true },
      { sortBy: '', descending: false },
    ])
  })

  it('filters once the user stops typing, and clears it', async () => {
    const { wrapper, click } = await openedOrders()
    await chooseOption(wrapper, 'filter-column', 'status')
    // Not the clock: Vue drops a click that came before its listener.
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    const field = wrapper.get<HTMLInputElement>('[name=filter-value]')
    field.element.value = 'paid'
    await field.trigger('input')
    expect(wrapper.findAll('tr.values')).toHaveLength(3)
    await vi.advanceTimersByTimeAsync(400)
    vi.useRealTimers()
    await flushPromises()
    expect(wrapper.findAll('tr.values')).toHaveLength(1)
    await click('clear-filter')

    expect(wrapper.findAll('tr.values')).toHaveLength(3)
  })

  it('turns pages', async () => {
    const databases = await mountDatabases([connection()])
    databases.service.rowsFound = orderRows(150)
    await databases.openOrders()

    await databases.click('next-rows')

    expect(databases.wrapper.get('footer').text()).toContain('101 to 150 of 150 rows')
    expect(databases.cellAt(0, 0).text()).toBe('101')
  })

  it('opens the row that a value points to', async () => {
    const { wrapper, service, cellAt } = await openedOrders()
    await cellAt(1, customer).trigger('click')

    await wrapper.get('[name=follow-link]').trigger('click')
    await flushPromises()

    const [, table, selection] = service.given('rows').at(-1) ?? []
    expect(table).toMatchObject({ name: 'customers' })
    expect(selection).toMatchObject({ column: 'id', value: '8' })
    expect(wrapper.findAll('[name=show-document]')).toHaveLength(2)
  })

  it('copies the picked cell with Ctrl+C', async () => {
    const { clipboard, cellAt } = await openedOrders()
    await cellAt(0, note).trigger('click')

    await cellAt(0, note).trigger('keydown', { key: 'c', ctrlKey: true })
    await flushPromises()

    expect(clipboard.text).toBe('Note 1')
  })

  it('shows what the table is made of', async () => {
    const { wrapper, click, clipboard } = await openedOrders()

    await click('show-structure')
    expect(wrapper.get('.structure').text()).toContain('Points to customers.id')
    expect(wrapper.get('.structure').text()).toContain('Primary key, counts up by itself')
    await click('copy-create')

    expect(clipboard.text).toContain('CREATE TABLE')
  })

  it('says why its rows cannot be changed', async () => {
    const databases = await mountDatabases([connection()])
    databases.service.shapeFound = ordersShape({ key: [] })

    await databases.openOrders()

    expect(databases.wrapper.text()).toContain('This table has no primary key')
    expect(databases.has('add-row')).toBe(false)
  })

  it('tries again after its rows could not be read', async () => {
    const databases = await mountDatabases([connection()])
    databases.service.errors.rows = databaseError('refused', { message: 'Denied', code: '1142' })
    await databases.openOrders()
    expect(databases.wrapper.get('[role=alert]').text()).toContain('MySQL error 1142')
    delete databases.service.errors.rows

    await databases.click('retry-table')

    expect(databases.wrapper.findAll('tr.values')).toHaveLength(3)
  })
})

describe('changes of rows', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('wait on screen until they are reviewed and applied', async () => {
    const { wrapper, service, closing, editors, cellAt, click, has, typeIn } = await openedOrders()

    await typeIn(0, note, 'Mine')
    expect(cellAt(0, note).text()).toBe('Mine')
    expect(wrapper.text()).toContain('1 change is not applied yet.')
    expect(closing.unappliedChanges).toBe(1)
    expect(service.given('apply')).toHaveLength(0)
    await click('review-changes')
    expect(editors.at(-1)?.host.textContent).toContain('UPDATE orders;')
    await click('apply-changes')

    expect(service.given('apply')).toHaveLength(1)
    expect(has('review-changes')).toBe(false)
    expect(wrapper.get('footer').text()).toContain('1 change applied.')
    expect(closing.unappliedChanges).toBe(0)
  })

  it('stay as they were when MySQL refuses them', async () => {
    const { wrapper, service, cellAt, click, typeIn } = await openedOrders()
    service.errors.apply = databaseError('refused', { message: 'Too long', code: '1406' })
    await typeIn(0, note, 'Mine')
    await click('review-changes')

    await click('apply-changes')
    expect(wrapper.get('dialog[open]').text()).toContain('Nothing was applied')
    await click('keep-editing')

    expect(cellAt(0, note).text()).toBe('Mine')
  })

  it('offers the new values when a row changed meanwhile', async () => {
    const { wrapper, service, click, typeIn } = await openedOrders()
    service.errors.apply = databaseError('row_changed', { row: '1', table: 'orders' })
    await typeIn(0, note, 'Mine')
    await click('review-changes')
    await click('apply-changes')

    await click('load-again')

    expect(wrapper.find('dialog[open]').exists()).toBe(false)
    expect(wrapper.text()).toContain('1 change is not applied yet.')
  })

  it('set NULL, delete and add rows', async () => {
    const { wrapper, cellAt, click } = await openedOrders()
    await cellAt(0, note).trigger('click')
    await click('set-null')
    expect(cellAt(0, note).text()).toBe('NULL')
    await cellAt(1, status).trigger('click')
    await click('delete-row')
    await click('add-row')

    expect(wrapper.findAll('tr.values')).toHaveLength(4)
    expect(wrapper.text()).toContain('3 changes are not applied yet.')
    await click('discard-changes')

    expect(wrapper.findAll('tr.values')).toHaveLength(3)
  })

  it('take Escape as a no', async () => {
    const { wrapper, cellAt } = await openedOrders()
    await cellAt(0, note).trigger('click')
    await cellAt(0, note).trigger('click')
    await wrapper.get('[name=cell-value]').setValue('Mine')

    await wrapper.get('[name=cell-value]').trigger('keydown', { key: 'Escape' })

    expect(cellAt(0, note).text()).toBe('Note 1')
  })

  it('are asked about before their table or connection closes', async () => {
    const { wrapper, click, has, typeIn } = await openedOrders()
    await typeIn(0, note, 'Mine')

    await click('close-document')
    expect(wrapper.get('dialog[open]').text()).toContain('Close orders?')
    await click('keep-changes')
    expect(has('close-document')).toBe(true)
    await click('disconnect')
    expect(wrapper.get('dialog[open]').text()).toContain('Disconnect storefront?')
    await click('lose-changes')

    expect(has('disconnect')).toBe(false)
  })

  it('come first when the user turns on read only', async () => {
    const { wrapper, service, click, typeIn } = await openedOrders()
    await typeIn(0, note, 'Mine')

    await click('read-only')

    expect(wrapper.get('dialog[open]').text()).toContain('Apply these changes?')
    expect(service.given('setReadOnly')).toHaveLength(0)
  })
})

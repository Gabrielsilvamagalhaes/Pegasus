import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection } from '../../../services/database/__tests__/databaseFixtures'
import { withAddedRow } from '../../../services/database/tableEdits'
import { databaseViewId, useViewTabStore } from '../../../stores/tabs/useViewTabStore'
import { inDatabases, openedDatabase } from '../../database/__tests__/openedDatabase'
import { useViewClosing } from '../useViewClosing'

describe('useViewClosing', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('ends the connection with its tab', async () => {
    const { service } = await openedDatabase([connection()])

    inDatabases(service, useViewClosing).made(databaseViewId('c-1'))

    expect(service.given('disconnect')).toEqual([['c-1']])
    expect(useViewTabStore().views).toHaveLength(0)
  })

  it('asks first while changes wait in it', async () => {
    const { openOrders, service, store } = await openedDatabase([connection()])
    const table = await openOrders()
    table.edits = withAddedRow(table.edits, 'new-1')

    inDatabases(service, useViewClosing).made(databaseViewId('c-1'))

    expect(store.leaving).not.toBeNull()
    expect(useViewTabStore().views).toHaveLength(1)
  })

  it('closes other views at once', async () => {
    const { service } = await openedDatabase([])
    const views = useViewTabStore()
    views.open({ kind: 'audit' })

    inDatabases(service, useViewClosing).made(views.views[0]?.viewId ?? '')

    expect(views.views).toHaveLength(0)
  })
})

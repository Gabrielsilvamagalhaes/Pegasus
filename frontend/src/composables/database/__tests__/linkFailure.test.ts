import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { readLinkFailure } from '../linkFailure'
import { openedDatabase } from './openedDatabase'

describe('readLinkFailure', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it.each([
    ['connection_lost', 'lost'],
    ['not_connected', 'lost'],
    ['refused', 'open'],
  ])('leaves the connection after %s as %s', async (kind, state) => {
    const { link } = await openedDatabase([connection()])

    expect(readLinkFailure(link, databaseError(kind)).code).toBe(`database.${kind}`)

    expect(link.state).toBe(state)
  })
})

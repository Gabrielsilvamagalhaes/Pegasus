import { expect, test } from 'vitest'
import type { LastConnection } from '../../../types/hostcards/lastConnection'
import {
  createWailsLastConnectionService,
  type LastConnectionBindings,
} from '../wailsLastConnectionService'

class FakeLastConnectionBindings implements LastConnectionBindings {
  listed: LastConnection[] | null = null

  async ListLastConnections(): Promise<LastConnection[] | null> {
    return this.listed
  }
}

test('lists the connections and hears of new ones', async () => {
  const bindings = new FakeLastConnectionBindings()
  const names: string[] = []
  const heard: string[] = []
  const events = {
    On: (name: string, listener: () => void) => {
      names.push(name)
      listener()
      return () => names.splice(0)
    },
  }
  const service = createWailsLastConnectionService(bindings, events)
  expect(await service.list()).toEqual([])
  bindings.listed = [{ hostId: 'a', at: 5 }]
  expect(await service.list()).toEqual([{ hostId: 'a', at: 5 }])
  const stop = service.onChanged(() => heard.push('changed'))
  expect([names, heard]).toEqual([['lastconnections:changed'], ['changed']])
  stop()
  expect(names).toEqual([])
})

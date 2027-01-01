import { expect, test } from 'vitest'
import type { ServerPort } from '../../../types/serverports/serverPort'
import { createWailsServerPortsService, type ServerPortsBindings } from '../wailsServerPortsService'

const node = { port: 5173, address: '127.0.0.1', name: 'node' }

/** The Go side with one port, which speaks `scheme`. */
class FakeServerPortsBindings implements ServerPortsBindings {
  readonly calls: unknown[][] = []
  listed: ServerPort[] | null = [node]
  constructor(private readonly scheme: string) {}

  private get open() {
    return { ...node, id: 'a', localPort: 5174, scheme: this.scheme }
  }

  async ServerPorts(id: string) {
    this.calls.push(['ServerPorts', id])
    return this.listed
  }

  async OpenServerPorts(id: string) {
    this.calls.push(['OpenServerPorts', id])
    return this.listed && [this.open]
  }

  async OpenServerPort(id: string, wanted: ServerPort) {
    this.calls.push(['OpenServerPort', id, wanted])
    return this.open
  }

  async CloseServerPort(id: string) {
    this.calls.push(['CloseServerPort', id])
  }
}

test('passes calls on and hears of changes', async () => {
  const bindings = new FakeServerPortsBindings('http')
  let change = () => {}
  const service = createWailsServerPortsService(bindings, {
    On: (_, listener) => {
      change = listener
      return () => {}
    },
  })
  const open = { ...node, id: 'a', localPort: 5174, scheme: 'http' }
  expect(await service.listening('s')).toEqual([node])
  expect(await service.opened('s')).toEqual([open])
  expect(await service.open('s', node)).toEqual(open)
  await service.close('a')
  expect(bindings.calls.slice(2)).toEqual([
    ['OpenServerPort', 's', node],
    ['CloseServerPort', 'a'],
  ])
  let heard = 0
  service.onChanged(() => heard++)
  change()
  expect(heard).toBe(1)
  bindings.listed = null
  expect([await service.listening('s'), await service.opened('s')]).toEqual([[], []])
})

test('refuses a scheme it does not know', async () => {
  const service = createWailsServerPortsService(new FakeServerPortsBindings('ftp'), {
    On: () => () => {},
  })
  await expect(service.open('s', node)).rejects.toThrow('invalid port scheme: ftp')
})

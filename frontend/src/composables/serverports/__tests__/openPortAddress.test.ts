import { expect, test } from 'vitest'
import type { OpenPort, PortScheme } from '../../../types/serverports/serverPort'
import { openPortAddress, openPortNotes, openPortPage } from '../openPortAddress'

test.each<[number, number, PortScheme, string, string | null, string[]]>([
  [3000, 3000, 'http', 'localhost:3000', 'http://localhost:3000', []],
  [3000, 3001, 'http', 'localhost:3001', 'http://localhost:3001', ['taken']],
  [80, 8080, 'http', 'localhost:8080', 'http://localhost:8080', []],
  [443, 8443, 'https', 'https://localhost:8443', 'https://localhost:8443', ['certificate']],
  [5432, 5433, '', 'localhost:5433', null, ['taken', 'notWeb']],
])('port %i, which is %i here and speaks "%s"', (port, localPort, scheme, address, page, notes) => {
  const open: OpenPort = { id: 'a', name: '', address: '127.0.0.1', port, localPort, scheme }
  expect([openPortAddress(open), openPortPage(open), openPortNotes(open)]).toEqual([
    address,
    page,
    notes,
  ])
})

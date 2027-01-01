import { expect, test } from 'vitest'
import type { EntryRow, TreeRow } from '../../../types/files/folderTree'
import { useTreeKeys } from '../useTreeKeys'

function row(path: string, level: number, isUnfolded?: boolean): EntryRow {
  const kind = isUnfolded === undefined ? 'file' : 'folder'
  const entry = { name: path, kind, isLink: false, isClosed: false, size: 0 } as const
  const place = { key: path, path, level, position: 1, count: 1 }
  return { ...place, kind: 'entry', entry, isUnfolded: isUnfolded ?? false }
}

const read = { isReading: false, failure: null, isRoots: false }
const folder = { entries: [], isCut: true, unlisted: 0, ...read }
const rows: TreeRow[] = [
  row('/open', 1, true),
  row('/open/a', 2),
  { kind: 'note', path: '/srv', key: 'note', level: 2, note: 'cut', folder },
  row('/shut', 1, false),
  row('/z', 1),
]

function pressIn(current: string, ...keys: (string | KeyboardEventInit)[]) {
  const done: string[] = []
  let at = current
  const act = (name: string) => (acted: EntryRow) => done.push(`${name} ${acted.path}`)
  const onKey = useTreeKeys({
    rows: () => rows,
    current: () => at,
    select: (path) => {
      at = path
    },
    toggle: (path) => done.push(`toggle ${path}`),
    open: act('open'),
    rename: act('rename'),
    remove: act('remove'),
    showMenu: act('menu'),
  })
  const events = keys.map((key) => {
    const init = typeof key === 'string' ? { key } : key
    const event = new KeyboardEvent('keydown', { cancelable: true, ...init })
    onKey(event)
    return event
  })
  return { at, done, prevented: events.map((event) => event.defaultPrevented) }
}

test.each([
  ['', ['ArrowDown'], '/open'],
  ['', ['ArrowUp'], '/open'],
  ['/open', ['ArrowDown', 'ArrowDown'], '/shut'],
  ['/open', ['ArrowUp'], '/open'],
  ['/open', ['End'], '/z'],
  ['/z', ['ArrowDown'], '/z'],
  ['/z', ['Home'], '/open'],
  ['/z', ['PageUp'], '/open'],
  ['/open', ['PageDown'], '/z'],
  ['/open', ['ArrowRight'], '/open/a'],
  ['/open/a', ['ArrowLeft'], '/open'],
  ['/open/a', ['ArrowRight'], '/open/a'],
])('from %j, %j goes to %s', (current, keys, reached) => {
  expect(pressIn(current, ...keys)).toMatchObject({ at: reached, done: [] })
})

test.each([
  ['/shut', 'ArrowRight', 'toggle /shut'],
  ['/open', 'ArrowLeft', 'toggle /open'],
  ['/z', 'Enter', 'open /z'],
  ['/z', ' ', 'open /z'],
  ['/z', 'F2', 'rename /z'],
  ['/z', 'Delete', 'remove /z'],
  ['/z', 'ContextMenu', 'menu /z'],
  ['/z', { key: 'F10', shiftKey: true }, 'menu /z'],
])('on %s, %j does %s', (current, key, done) => {
  expect(pressIn(current, key).done).toEqual([done])
})

test('leaves the other keys to the window', () => {
  const pressed = pressIn('/z', 'a', { key: 'Delete', ctrlKey: true }, 'F10', 'Tab')
  expect([pressed.done, pressed.prevented]).toEqual([[], [false, false, false, false]])
  expect(pressIn('', 'Delete').done).toEqual([])
})

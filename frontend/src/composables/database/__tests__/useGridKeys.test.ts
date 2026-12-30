import { describe, expect, it } from 'vitest'
import type { CellPlace } from '../../../types/database/document'
import { useGridKeys } from '../useGridKeys'

function gridAt(row: string, column: number) {
  const told: [string, CellPlace][] = []
  const onGridKey = useGridKeys({
    rows: () => ['a', 'b', 'c'],
    columnCount: () => 2,
    picked: () => ({ row, column }),
    pick: (place) => told.push(['pick', place]),
    type: (place) => told.push(['type', place]),
    copy: (place) => told.push(['copy', place]),
  })
  const press = (key: string, ctrlKey = false) => {
    const event = new KeyboardEvent('keydown', { key, ctrlKey, cancelable: true })
    onGridKey(event)
    return event.defaultPrevented
  }
  return { told, press }
}

describe('useGridKeys', () => {
  it.each([
    ['ArrowDown', { row: 'c', column: 1 }],
    ['ArrowUp', { row: 'a', column: 1 }],
    ['ArrowLeft', { row: 'b', column: 0 }],
    ['ArrowRight', { row: 'b', column: 1 }],
    ['PageDown', { row: 'c', column: 1 }],
  ])('%s moves and stays within the grid', (key, place) => {
    const { told, press } = gridAt('b', 1)

    expect(press(key)).toBe(true)

    expect(told).toEqual([['pick', place]])
  })

  it('types with Enter and copies with Ctrl+C', () => {
    const { told, press } = gridAt('b', 1)

    press('Enter')
    press('c', true)

    expect(told.map(([name]) => name)).toEqual(['type', 'copy'])
  })

  it('leaves other keys to the window', () => {
    const { told, press } = gridAt('b', 1)

    expect(press('c')).toBe(false)
    expect(told).toEqual([])
  })
})

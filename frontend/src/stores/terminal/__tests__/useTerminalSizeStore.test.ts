import { createPinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { useTerminalSizeStore } from '../useTerminalSizeStore'

test('starts with the size of a new PTY and keeps the last one', () => {
  setActivePinia(createPinia())
  const sizes = useTerminalSizeStore()
  expect(sizes.latest).toEqual({ columns: 80, rows: 24 })
  sizes.note({ columns: 65, rows: 38 })
  expect(sizes.latest).toEqual({ columns: 65, rows: 38 })
})

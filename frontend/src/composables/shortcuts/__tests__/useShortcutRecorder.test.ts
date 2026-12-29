import { expect, test } from 'vitest'
import { defaultShortcuts } from '../../../services/shortcuts/defaultShortcuts'
import type { ShortcutSlot } from '../../../types/shortcuts/shortcut'
import { useShortcutRecorder } from '../useShortcutRecorder'

function record(slot: ShortcutSlot = { action: 'chat', index: 0 }) {
  const recorder = useShortcutRecorder(slot, () => defaultShortcuts)
  const press = (key: string, init: KeyboardEventInit = {}) => {
    const event = new KeyboardEvent('keydown', { key, cancelable: true, ...init })
    return [recorder.press(event), event.defaultPrevented]
  }
  const release = (key: string, init: KeyboardEventInit = {}) =>
    recorder.release(new KeyboardEvent('keyup', { key, ...init }))
  return { recorder, press, release }
}

const ctrl = { ctrlKey: true }
const ctrlShift = { ctrlKey: true, shiftKey: true }

test('shows the keys while they are held, and keeps them once they are complete', () => {
  const { recorder, press, release } = record()
  // As WebKitGTK tells of it: without the modifier that this key is.
  press('Control')
  expect(recorder.keys.value).toEqual(['Ctrl'])
  press('Shift', ctrl)
  expect(recorder.keys.value).toEqual(['Ctrl', 'Shift'])
  release('Shift', ctrlShift)
  expect([recorder.keys.value, recorder.canSave.value]).toEqual([['Ctrl'], false])
  press('Y', ctrlShift)
  release('Y', ctrlShift)
  release('Control', ctrl)
  expect(recorder.keys.value).toEqual(['Ctrl', 'Shift', 'Y'])
  expect([recorder.combination.value, recorder.canSave.value]).toEqual(['Ctrl+Shift+Y', true])
})

test('the next key press starts over', () => {
  const { recorder, press } = record()
  press('Y', ctrlShift)
  press('Control')
  expect([recorder.keys.value, recorder.verdict.value]).toEqual([['Ctrl'], null])
  recorder.letGo()
  expect(recorder.keys.value).toEqual([])
})

test('tells what saving means', () => {
  const { recorder, press } = record()
  press('P', ctrlShift)
  expect(recorder.verdict.value).toEqual({ kind: 'taken', owner: 'search', isOnlyOne: true })
  expect([recorder.weight.value, recorder.canSave.value]).toEqual(['warning', true])
  press('c', ctrl)
  expect([recorder.weight.value, recorder.canSave.value]).toEqual(['refused', false])
})

test('Enter saves, Esc cancels and Tab goes on to the buttons', () => {
  const { recorder, press } = record()
  expect(press('Enter')).toEqual(['save', true])
  expect(press('Escape')).toEqual(['cancel', true])
  expect(press('Tab')).toEqual(['left', false])
  expect(press('Tab', { shiftKey: true })).toEqual(['left', false])
  expect(recorder.combination.value).toBeNull()
  expect(press('Enter', ctrl)).toEqual(['recording', true])
  expect(recorder.combination.value).toBe('Ctrl+Enter')
})

test('Tab can take a suggestion, so there it is a key like others', () => {
  const { recorder, press } = record({ action: 'takeSuggestion', index: 1 })
  expect(press('Tab')).toEqual(['recording', true])
  expect(recorder.verdict.value).toEqual({ kind: 'unchanged' })
})

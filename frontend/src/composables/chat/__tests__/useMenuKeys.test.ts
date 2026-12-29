import { expect, it } from 'vitest'
import { shallowRef } from 'vue'
import { useMenuKeys } from '../useMenuKeys'

it('moves the focus around the menu and leaves other keys alone', () => {
  const menu = document.body.appendChild(document.createElement('div'))
  const buttons = ['a', 'b', 'c'].map((text) => {
    const button = menu.appendChild(document.createElement('button'))
    button.textContent = text
    return button
  })
  const onKeydown = useMenuKeys(shallowRef(menu))
  buttons[0]?.focus()
  const press = (key: string) => {
    const event = new KeyboardEvent('keydown', { key, cancelable: true })
    onKeydown(event)
    return [document.activeElement?.textContent, event.defaultPrevented]
  }
  expect(press('ArrowUp')).toEqual(['c', true])
  expect(press('ArrowDown')).toEqual(['a', true])
  expect(press('End')).toEqual(['c', true])
  expect(press('Home')).toEqual(['a', true])
  expect(press('x')).toEqual(['a', false])
})

import { afterEach, expect, test } from 'vitest'
import { terminalFieldOf } from '../terminalField'

afterEach(() => {
  document.body.innerHTML = ''
})

test('finds the field of the terminal of a tab, and not that of another', () => {
  document.body.innerHTML = `
    <div data-panel="one"><div class="screen"><textarea name="one"></textarea></div></div>
    <div data-panel="two"><div class="screen"><textarea name="two"></textarea></div></div>
    <div data-panel="ended"><input></div>`
  expect(terminalFieldOf('two')?.getAttribute('name')).toBe('two')
  expect(terminalFieldOf('ended')).toBeNull()
})

import { EditorView } from '@codemirror/view'
import { afterEach, expect, test, vi } from 'vitest'
import { combinationOf } from '../../../shortcuts/keyCombination'
import type { EditorScreen } from '../../editorKit'
import { loadCodeMirrorKit } from '../loadCodeMirrorKit'

const open: EditorScreen[] = []
afterEach(() => {
  for (const screen of open.splice(0)) screen.dispose()
  document.body.innerHTML = ''
})

async function openEditor(path: string, text: string) {
  const kit = await loadCodeMirrorKit({})
  const buffer = kit.createBuffer(path, text)
  const host = document.body.appendChild(document.createElement('div'))
  let saves = 0
  const screen = kit.openScreen(host, {
    isSaveKey: (pressed) => combinationOf(pressed) === 'Ctrl+S',
    onSave: () => saves++,
  })
  open.push(screen)
  screen.show(buffer, 'Text of a file')
  const view = EditorView.findFromDOM(host) as EditorView
  const type = (insert: string) => view.dispatch({ changes: { from: 0, insert } })
  return { kit, buffer, host, screen, view, type, saves: () => saves }
}

test('gives a text back byte by byte, whatever its line ends are', async () => {
  for (const text of ['a\r\nb', '\uFEFFa\nb\n', 'a\r\nb\nc\rd', '']) {
    const { buffer } = await openEditor('/a.txt', text)
    expect(buffer.isChanged()).toBe(false)
    expect(buffer.toSave().text).toBe(text)
  }
})

test('knows what is not saved, also of what was typed while it was saved', async () => {
  const { buffer, type } = await openEditor('/a.txt', 'one\r\ntwo')
  let told = 0
  const stop = buffer.onChanged(() => told++)
  type('zero\n')
  expect([buffer.isChanged(), told]).toEqual([true, 1])
  const sent = buffer.toSave()
  expect(sent.text).toBe('zero\r\none\r\ntwo')
  type('more ')
  sent.saved()
  expect(buffer.isChanged()).toBe(true)
  buffer.toSave().saved()
  expect(buffer.isChanged()).toBe(false)
  stop()
  type('x')
  expect(told).toBe(4)
})

test('shows the text of the server in place of its own', async () => {
  const { buffer, view, type } = await openEditor('/a.txt', 'mine')
  type('still ')
  buffer.load('theirs\r\n')
  expect([view.state.doc.toString(), buffer.isChanged()]).toEqual(['theirs\n', false])
  expect(buffer.toSave().text).toBe('theirs\r\n')
})

test('one editor goes from text to text, and each keeps what was typed', async () => {
  const { kit, buffer, host, screen, view, type } = await openEditor('/a.txt', 'first')
  type('my ')
  screen.show(kit.createBuffer('/b.txt', 'second'), 'Text of b.txt')
  expect(view.state.doc.toString()).toBe('second')
  expect(host.querySelector('[role=textbox]')?.getAttribute('aria-label')).toBe('Text of b.txt')
  buffer.load('changed meanwhile')
  screen.show(buffer, 'Text of a.txt')
  expect(view.state.doc.toString()).toBe('changed meanwhile')
})

test('Ctrl+S saves, and no other key with S does', async () => {
  const { host, saves } = await openEditor('/a.txt', '')
  const press = (init: KeyboardEventInit) => {
    const event = new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init })
    host.querySelector('[role=textbox]')?.dispatchEvent(event)
    return event.defaultPrevented
  }
  expect(press({ key: 's', ctrlKey: true })).toBe(true)
  press({ key: 's' })
  press({ key: 's', ctrlKey: true, altKey: true })
  expect(saves()).toBe(1)
})

test('draws both sides of a difference, and takes it away', async () => {
  const kit = await loadCodeMirrorKit({})
  const host = document.body.appendChild(document.createElement('div'))
  const difference = { path: '/a', theirs: 'same\ntheirs\n', mine: 'same\nmine\n' }
  const remove = kit.showDifference(host, difference)
  expect(host.querySelector('.cm-deletedChunk')?.textContent).toContain('theirs')
  expect(host.querySelector('.cm-changedLine')?.textContent).toContain('mine')
  remove()
  expect(host.childElementCount).toBe(0)
})

// Without it the cursor stayed where the letters of the font before had it.
test('measures the cursor again for another font, and keeps the selection', async () => {
  const { screen, view } = await openEditor('/a.txt', 'one two')
  view.dispatch({ selection: { anchor: 1, head: 3 } })
  const measured = vi.spyOn(view, 'requestMeasure')
  screen.followFont()
  expect(measured).toHaveBeenCalled()
  expect(view.state.selection.main).toMatchObject({ anchor: 1, head: 3 })
})

test('puts in a text that is not saved yet', async () => {
  const { buffer, view } = await openEditor('/AGENTS.md', '')
  let told = 0
  buffer.onChanged(() => told++)
  buffer.write('# web-1\n')
  expect([view.state.doc.toString(), buffer.isChanged()]).toEqual(['# web-1\n', true])
  expect(told).toBeGreaterThan(0)
})

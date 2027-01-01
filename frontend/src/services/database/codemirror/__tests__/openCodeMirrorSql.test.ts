import { EditorView, runScopeHandlers } from '@codemirror/view'
import { afterEach, expect, test } from 'vitest'
import type { SqlEditor } from '../../sqlEditor'
import { loadCodeMirrorSql, loadMysqlPainter } from '../loadCodeMirrorSql'

const open: SqlEditor[] = []
afterEach(() => {
  for (const editor of open.splice(0)) editor.dispose()
  document.body.innerHTML = ''
})

async function openSql(text: string, isReadOnly = false) {
  const host = document.body.appendChild(document.createElement('div'))
  const typed: string[] = []
  let runs = 0
  let saves = 0
  const editor = (await loadCodeMirrorSql())(host, {
    text,
    label: 'Query',
    isReadOnly,
    onChanged: (now) => typed.push(now),
    onRun: () => runs++,
    onSave: () => saves++,
  })
  open.push(editor)
  const view = EditorView.findFromDOM(host) as EditorView
  return { host, editor, view, typed, runs: () => runs, saves: () => saves }
}

test('tells what is typed, and gives the selection or else all of it', async () => {
  const { editor, view, typed } = await openSql('SELECT 1')
  view.dispatch({ changes: { from: 8, insert: ';' } })
  expect(typed).toEqual(['SELECT 1;'])
  expect(editor.chosenText()).toBe('SELECT 1;')
  view.dispatch({ selection: { anchor: 0, head: 6 } })
  expect(editor.chosenText()).toBe('SELECT')
})

test('Ctrl+Enter runs the query and adds no line', async () => {
  const { editor, view, runs } = await openSql('SELECT 1')
  const pressed = new KeyboardEvent('keydown', { key: 'Enter', ctrlKey: true })
  expect(runScopeHandlers(view, pressed, 'editor')).toBe(true)
  expect([runs(), editor.chosenText()]).toEqual([1, 'SELECT 1'])
})

test('Ctrl+S saves the query and types nothing', async () => {
  const { editor, view, saves } = await openSql('SELECT 1')
  const pressed = new KeyboardEvent('keydown', { key: 's', ctrlKey: true })
  expect(runScopeHandlers(view, pressed, 'editor')).toBe(true)
  expect([saves(), editor.chosenText()]).toEqual([1, 'SELECT 1'])
})

test('paints SQL in the colors of the editor', async () => {
  const paint = await loadMysqlPainter()
  const pieces = paint("SELECT name FROM t WHERE a = 'x'")
  expect(pieces.map(({ text }) => text).join('')).toBe("SELECT name FROM t WHERE a = 'x'")
  const lookOf = (word: string) => pieces.find(({ text }) => text.includes(word))?.look
  expect(lookOf('SELECT')).toBeTruthy()
  expect(lookOf('SELECT')).toBe(lookOf('WHERE'))
  expect(lookOf("'x'")).not.toBe(lookOf('SELECT'))
  expect(lookOf('name')).toBe('')
})

test('one to be read takes a new text and no typing', async () => {
  const { host, editor } = await openSql('COMMIT;', true)
  editor.show('ROLLBACK;')
  expect(host.textContent).toContain('ROLLBACK;')
  const content = host.querySelector('.cm-content')
  expect(content?.getAttribute('contenteditable')).toBe('false')
  expect(content?.getAttribute('aria-label')).toBe('Query')
})

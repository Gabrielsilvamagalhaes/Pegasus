import { EditorView, runScopeHandlers } from '@codemirror/view'
import { afterEach, expect, test } from 'vitest'
import type { SqlEditor } from '../../sqlEditor'
import { loadCodeMirrorSql } from '../loadCodeMirrorSql'

const open: SqlEditor[] = []
afterEach(() => {
  for (const editor of open.splice(0)) editor.dispose()
  document.body.innerHTML = ''
})

async function openSql(text: string, isReadOnly = false) {
  const host = document.body.appendChild(document.createElement('div'))
  const typed: string[] = []
  let runs = 0
  const editor = (await loadCodeMirrorSql())(host, {
    text,
    label: 'Query',
    isReadOnly,
    onChanged: (now) => typed.push(now),
    onRun: () => runs++,
  })
  open.push(editor)
  const view = EditorView.findFromDOM(host) as EditorView
  return { host, editor, view, typed, runs: () => runs }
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

test('one to be read takes a new text and no typing', async () => {
  const { host, editor } = await openSql('COMMIT;', true)
  editor.show('ROLLBACK;')
  expect(host.textContent).toContain('ROLLBACK;')
  const content = host.querySelector('.cm-content')
  expect(content?.getAttribute('contenteditable')).toBe('false')
  expect(content?.getAttribute('aria-label')).toBe('Query')
})

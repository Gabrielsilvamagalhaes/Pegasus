import { HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import type { Extension } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import { tags } from '@lezer/highlight'

/**
 * The colors of code. Gold and red mean the agent and a failure, so no code has them.
 *
 * @example highlightTree(tree, codeColours, (from, to, classes) => paint(from, to, classes))
 */
export const codeColours = HighlightStyle.define([
  {
    tag: [
      tags.keyword,
      tags.propertyName,
      tags.tagName,
      tags.attributeName,
      tags.definition(tags.variableName),
    ],
    color: 'var(--you)',
  },
  { tag: [tags.string, tags.special(tags.string), tags.regexp], color: 'var(--code-string)' },
  { tag: [tags.number, tags.bool, tags.null, tags.atom], color: 'var(--code-value)' },
  { tag: [tags.comment, tags.meta], color: 'var(--text-muted)' },
  { tag: tags.heading, color: 'var(--you)', fontWeight: '700' },
  { tag: tags.strong, fontWeight: '700' },
  { tag: [tags.link, tags.url], textDecoration: 'underline' },
])

const look = EditorView.theme(
  {
    '&': { height: '100%', backgroundColor: 'transparent', color: 'var(--text)', fontSize: '13px' },
    '&.cm-focused': { outline: 'none' },
    '.cm-scroller': { fontFamily: 'var(--font-terminal)', lineHeight: '20px' },
    '.cm-content': { padding: '4px 0', caretColor: 'var(--you)' },
    '.cm-line': { padding: '0 14px 0 6px' },
    '.cm-gutters': { border: '0', backgroundColor: 'var(--surface)', color: 'var(--text-muted)' },
    '.cm-lineNumbers .cm-gutterElement': { minWidth: '38px', padding: '0 8px 0 6px' },
    '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'var(--code-line)' },
    '.cm-activeLineGutter': { color: 'var(--text)' },
    '.cm-cursor': { borderLeft: '2px solid var(--you)' },
    '&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground':
      { backgroundColor: 'var(--code-selection)' },
    '&.cm-focused .cm-matchingBracket': { backgroundColor: 'var(--surface-selected)' },
    '&.cm-focused .cm-nonmatchingBracket': { backgroundColor: 'transparent' },
    '.cm-searchMatch': { outline: '1px solid var(--field-border)', backgroundColor: 'transparent' },
    '.cm-searchMatch-selected': {
      outlineColor: 'var(--you)',
      backgroundColor: 'var(--code-selection)',
    },
    '.cm-specialChar': { color: 'var(--danger)' },
    '.cm-collapsedLines': {
      background: 'var(--surface-raised)',
      color: 'var(--text-muted)',
      fontFamily: 'var(--font-ui)',
    },
  },
  { dark: true },
)

/**
 * The look of the editor, from the variables of styles/base.css. What the search bar
 * and the difference need besides is in codeMirror.css.
 *
 * @example EditorState.create({ doc, extensions: [editorTheme] })
 */
export const editorTheme: Extension = [look, syntaxHighlighting(codeColours)]

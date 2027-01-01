import { MySQL } from '@codemirror/lang-sql'
import { highlightTree } from '@lezer/highlight'
import { codeColours } from '../../files/codemirror/editorTheme'
import type { PaintedSql, PaintSql } from '../sqlPainter'

/**
 * Cuts SQL into the colors of the editor. Their styles are in the page once an editor is,
 * so this is for what shows beside one.
 *
 * @example paintMysql('SELECT 1') // [{ text: 'SELECT', look: 'ͼ1' }, { text: ' ', look: '' }, ...]
 */
export const paintMysql: PaintSql = (text) => {
  const pieces: PaintedSql[] = []
  let end = 0
  const plainUntil = (place: number) => {
    if (place > end) pieces.push({ text: text.slice(end, place), look: '' })
    end = place
  }
  highlightTree(MySQL.language.parser.parse(text), codeColours, (from, to, look) => {
    plainUntil(from)
    pieces.push({ text: text.slice(from, to), look })
    end = to
  })
  plainUntil(text.length)
  return pieces
}

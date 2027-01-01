import type { ScreenSpan, ScreenToApprove } from '../../../types/inputapproval/screenToApprove'

/** A stretch of plain text, overridable field by field. */
export function screenSpan(text: string, over: Partial<ScreenSpan> = {}): ScreenSpan {
  const plain = { isBold: false, isFaint: false, isItalic: false, isUnderlined: false }
  const style = { foreground: '', background: '', isReversed: false, isCursor: false }
  return { text, ...plain, ...style, ...over }
}

/** The screen of vim at its second line, overridable field by field. */
export function vimScreen(over: Partial<ScreenToApprove> = {}): ScreenToApprove {
  const second = [screenSpan('l', { isCursor: true }), screenSpan('isten 80;')]
  const rows = [[screenSpan('server {')], second, []]
  const cursor = { cursorRow: 2, cursorColumn: 1, cursorText: 'listen 80;' }
  return { columns: 80, rows, ...cursor, marked: [], isLive: false, version: 1, ...over }
}

/** The screen of htop, which draws by itself, overridable field by field. */
export function htopScreen(over: Partial<ScreenToApprove> = {}): ScreenToApprove {
  const marked = ['2210 node server.js']
  const rows = [[screenSpan('2210 node server.js', { isReversed: true })]]
  const cursor = { cursorRow: 0, cursorColumn: 0, cursorText: '' }
  return { columns: 80, rows, ...cursor, marked, isLive: true, version: 1, ...over }
}

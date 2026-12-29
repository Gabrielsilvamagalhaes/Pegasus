import type { ApprovalPart } from '../../types/approval/approval'
import type { TransferQuestion } from '../../types/transfer/transfer'

/** How the backend ends a line: the escape it shows, before the real line end. */
const shownLineEnd = '\\n'

function dropShownLineEnd(line: ApprovalPart[]): void {
  const last = line.at(-1)
  if (!last?.escaped || !last.text.endsWith(shownLineEnd)) return
  line.pop()
  const rest = last.text.slice(0, -shownLineEnd.length)
  if (rest) line.push({ text: rest, escaped: true })
}

/**
 * Splits the parts of a request at its real line ends. An escaped part never
 * holds one, so nothing a path spells out can start a line.
 *
 * @example const [direction, from] = splitLines(request.parts)
 */
export function splitLines(parts: ApprovalPart[]): ApprovalPart[][] {
  let line: ApprovalPart[] = []
  const lines = [line]
  for (const part of parts) {
    const pieces = part.escaped ? [part.text] : part.text.split('\n')
    pieces.forEach((text, index) => {
      if (index > 0) {
        dropShownLineEnd(line)
        line = []
        lines.push(line)
      }
      if (text) line.push({ text, escaped: part.escaped })
    })
  }
  return lines
}

/**
 * The text of parts, as it is shown.
 *
 * @example textOfParts(line) // "upload"
 */
export const textOfParts = (line: ApprovalPart[]): string => line.map((part) => part.text).join('')

/**
 * Reads the request of a transfer, or null when it is not one this version
 * knows, so that it is then shown whole.
 *
 * @example const question = readTransferQuestion(request.parts)
 */
export function readTransferQuestion(parts: ApprovalPart[]): TransferQuestion | null {
  const [first, from, to, sizeLine, destinationLine, askedRemote, ...host] = splitLines(parts)
  if (!first || !from || !to || !sizeLine || !destinationLine) return null
  if (!askedRemote || host.length === 0) return null
  const direction = textOfParts(first)
  const destination = textOfParts(destinationLine)
  const size = Number(textOfParts(sizeLine))
  if (direction !== 'upload' && direction !== 'download') return null
  if (destination !== 'new' && destination !== 'overwrite') return null
  if (!Number.isInteger(size) || size < 0) return null
  const hostName = host.map(textOfParts).join(' ')
  const overwrites = destination === 'overwrite'
  return { direction, from, to, size, overwrites, askedRemote, hostName }
}

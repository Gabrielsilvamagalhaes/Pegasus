import type { ApprovalPart } from '../../types/approval/approval'
import type { FolderQuestion } from '../../types/transfer/folder'
import { splitLines, textOfParts } from './transferQuestion'

function countOf(line: ApprovalPart[]): number | null {
  const count = Number(textOfParts(line) || Number.NaN)
  return Number.isInteger(count) && count >= 0 ? count : null
}

/** The three numbers of the summary, or null when one of them is none. */
function countsOf(lines: ApprovalPart[][]): [number, number, number] | null {
  const [files, bytes, overwritten] = lines.map(countOf)
  if (files == null || bytes == null || overwritten == null) return null
  return [files, bytes, overwritten]
}

/**
 * Reads the summary of a folder to copy, or null when it is not one this version knows:
 * such a request can be denied only.
 *
 * @example const question = readFolderQuestion(request.parts)
 */
export function readFolderQuestion(parts: ApprovalPart[]): FolderQuestion | null {
  const lines = splitLines(parts)
  const [first, from, to] = lines
  const [destinationLine, askedRemote, ...host] = lines.slice(6)
  if (!first || !from || !to || !destinationLine || !askedRemote || !host.length) return null
  const direction = textOfParts(first)
  const destination = textOfParts(destinationLine)
  const counts = countsOf(lines.slice(3, 6))
  if (direction !== 'upload' && direction !== 'download') return null
  if (!counts || (destination !== 'new' && destination !== 'merge')) return null
  const [files, bytes, overwritten] = counts
  const creates = destination === 'new'
  const hostName = host.map(textOfParts).join(' ')
  return { direction, from, to, files, bytes, overwritten, creates, askedRemote, hostName }
}

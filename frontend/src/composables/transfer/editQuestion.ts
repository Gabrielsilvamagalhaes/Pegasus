import type { ApprovalPart } from '../../types/approval/approval'
import type { EditQuestion } from '../../types/transfer/transfer'
import { splitLines, textOfParts } from './transferQuestion'

/**
 * Reads the request of an edit, or null when it is not one this version knows, so that it
 * is then shown whole.
 *
 * @example const question = readEditQuestion(request.parts)
 */
export function readEditQuestion(parts: ApprovalPart[]): EditQuestion | null {
  const [path, sizeLine, targetLine, askedPath, ...host] = splitLines(parts)
  if (!path || !sizeLine || !targetLine || !askedPath || host.length === 0) return null
  const target = textOfParts(targetLine)
  if (target !== 'new' && target !== 'existing') return null
  const size = Number(textOfParts(sizeLine))
  if (!Number.isInteger(size) || size < 0) return null
  const hostName = host.map(textOfParts).join(' ')
  return { path, size, creates: target === 'new', askedPath, hostName }
}

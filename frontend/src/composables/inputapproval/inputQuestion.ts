import type { ApprovalPart } from '../../types/approval/approval'
import {
  type InputKey,
  type InputQuestion,
  inputKeys,
} from '../../types/inputapproval/inputQuestion'
import { splitLines } from '../transfer/transferQuestion'

const textOf = (line: ApprovalPart[]): string => line.map((part) => part.text).join('')

/** Puts lines together again, without the sign that stands for each line end. */
function joinLines(lines: ApprovalPart[][]): ApprovalPart[] {
  return lines.flatMap((line, index) =>
    index === 0 ? line : [{ text: '\n', escaped: false }, ...line],
  )
}

/** Returns null when one of the names is no key this version knows. */
function readKeys(names: string): InputKey[] | null {
  const wanted = names.split(' ').filter(Boolean)
  const known = wanted.flatMap((name) => inputKeys.find((key) => key === name) ?? [])
  return known.length === wanted.length ? known : null
}

/** Splits lines after as many as count says, or returns null when that is no number of them. */
function takeCounted(
  count: ApprovalPart[],
  lines: ApprovalPart[][],
): { taken: ApprovalPart[][]; rest: ApprovalPart[][] } | null {
  const written = textOf(count)
  const length = Number(written)
  if (!/^\d+$/.test(written) || length > lines.length) return null
  return { taken: lines.slice(0, length), rest: lines.slice(length) }
}

/**
 * Reads the request about an input, or null when it is not one this version knows, so
 * that it is then shown whole.
 *
 * @example const question = readInputQuestion(request.parts)
 */
export function readInputQuestion(parts: ApprovalPart[]): InputQuestion | null {
  const [state, text, keyLine, countLine, ...rest] = splitLines(parts)
  if (!state || !text || !keyLine || !countLine) return null
  const command = takeCounted(countLine, rest)
  const [markedLine, ...others] = command?.rest ?? []
  const marked = markedLine && takeCounted(markedLine, others)
  const keys = readKeys(textOf(keyLine))
  const isRepeated = textOf(state) === 'repeated'
  if (!keys || (!isRepeated && textOf(state) !== 'first')) return null
  if (!command?.taken.length || !marked?.rest.length) return null
  return {
    isRepeated,
    text,
    keys,
    command: joinLines(command.taken),
    marked: marked.taken,
    screen: joinLines(marked.rest),
  }
}

/**
 * What is typed, in its order, with the name of each key marked as what cannot be seen
 * is. A line ends after Enter, if anything follows.
 *
 * @example typedParts(question, (key) => t(`inputapproval.keys.${key}`))
 */
export function typedParts(
  question: InputQuestion,
  labelOf: (key: InputKey) => string,
): ApprovalPart[] {
  const pressed = question.keys.flatMap((key, index) => {
    const isLineEnd = key === 'enter' && index < question.keys.length - 1
    const label = { text: labelOf(key), escaped: true }
    return isLineEnd ? [label, { text: '\n', escaped: false }] : [label]
  })
  return [...question.text, ...pressed]
}

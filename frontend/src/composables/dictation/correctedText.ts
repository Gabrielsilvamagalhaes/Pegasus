import { keptWords } from './keptWords'

/** A part of a text, and whether it is not as it was. */
export interface TextPart {
  text: string
  isChanged: boolean
}

/**
 * The parts of `next`, which together are all of it. The words that `previous` did not
 * have are changed.
 *
 * @example correctedText('git pool', 'git pull') // 'git ' as it was, and 'pull' changed
 */
export function correctedText(previous: string, next: string): TextPart[] {
  const words = next.split(/\s+/).filter(Boolean)
  const kept = keptWords(previous.split(/\s+/).filter(Boolean), words)
  let place = 0
  return next
    .split(/(\s+)/)
    .filter(Boolean)
    .map((text) => ({ text, isChanged: Boolean(text.trim()) && kept[place++] === -1 }))
}

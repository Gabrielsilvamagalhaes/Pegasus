import { keptWords } from './keptWords'

/** One letter, and how long it waits before it appears, in milliseconds. */
export interface FormedLetter {
  text: string
  wait: number
}

/** One word of a text that is still growing. */
export interface FormedWord {
  /** Stays the same while only the capitals or the punctuation of the word change. */
  key: number
  letters: FormedLetter[]
  /** Whether it took the place of another word, with more of the text behind it. */
  isCorrected: boolean
}

/** Letters come one after the other, and all of them before the next text does. */
const letterStep = 26
const longestWait = 900

const textOf = ({ letters }: FormedWord) => letters.map(({ text }) => text).join('')

/**
 * The words of `text`. Those that were in `previous` keep their letters as they are, so
 * only what is new forms on the screen.
 *
 * @example formedWords(formedWords([], 'git'), 'git pull')[1].letters[0] // { text: 'p', wait: 0 }
 */
export function formedWords(previous: readonly FormedWord[], text: string): FormedWord[] {
  const words = text.split(/\s+/).filter(Boolean)
  const kept = keptWords(previous.map(textOf), words)
  const lastKept = kept.findLastIndex((old) => old >= 0)
  let nextKey = Math.max(-1, ...previous.map(({ key }) => key)) + 1
  const drawn = words.map((word, place) => {
    const old = previous[kept[place] ?? -1]
    return {
      key: old?.key ?? nextKey++,
      letters: [...word],
      old: old?.letters ?? [],
      // Once corrected it stays so, or its letters would form after all.
      isCorrected: old?.isCorrected ?? place < lastKept,
    }
  })
  const isForming = (word: (typeof drawn)[number], n: number) => !word.isCorrected && !word.old[n]
  const added = drawn.reduce(
    (sum, word) => sum + word.letters.filter((_, n) => isForming(word, n)).length,
    0,
  )
  const step = Math.min(letterStep, longestWait / Math.max(1, added))
  let count = 0
  const waitOf = (word: (typeof drawn)[number], n: number) =>
    word.old[n]?.wait ?? (isForming(word, n) ? Math.round(step * count++) : 0)
  return drawn.map((word) => ({
    key: word.key,
    letters: word.letters.map((letter, n) => ({ text: letter, wait: waitOf(word, n) })),
    isCorrected: word.isCorrected,
  }))
}

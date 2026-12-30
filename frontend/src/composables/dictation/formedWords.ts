/** One letter, and how long it waits before it appears, in milliseconds. */
export interface FormedLetter {
  text: string
  wait: number
}

/** One word of a text that is still growing. */
export interface FormedWord {
  /** Stays the same while only the capitals or the punctuation of the word change. */
  key: string
  letters: FormedLetter[]
}

/** Letters come one after the other, and all of them before the next text does. */
const letterStep = 26
const longestWait = 900

const keyOf = (word: string, place: number) =>
  `${place} ${word.toLowerCase().replace(/[^\p{L}\p{N}]/gu, '')}`

/**
 * The words of `text`. Those that were in `previous` keep their letters as they are, so
 * only what is new forms on the screen.
 *
 * @example formedWords(formedWords([], 'git'), 'git pull')[1].letters[0] // { text: 'p', wait: 0 }
 */
export function formedWords(previous: readonly FormedWord[], text: string): FormedWord[] {
  const known = new Map(previous.map((word) => [word.key, word.letters]))
  const words = text.split(/\s+/).filter(Boolean)
  const drawn = words.map((word, place) => {
    const key = keyOf(word, place)
    return { key, letters: [...word], old: known.get(key) ?? [] }
  })
  const added = drawn.reduce((sum, { letters, old }) => {
    return sum + Math.max(0, letters.length - old.length)
  }, 0)
  const step = Math.min(letterStep, longestWait / Math.max(1, added))
  let count = 0
  return drawn.map(({ key, letters, old }) => ({
    key,
    letters: letters.map((letter, n) => ({
      text: letter,
      wait: old[n]?.wait ?? Math.round(step * count++),
    })),
  }))
}

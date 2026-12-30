/** Alike for the user: only the capitals or the punctuation are others. */
const plain = (word: string) => word.toLowerCase().replace(/[^\p{L}\p{N}]/gu, '') || word

/**
 * Tells for each word of `next` which word of `previous` it is, or -1 for one that is
 * new. A word that was put in between leaves those behind it what they were.
 *
 * @example keptWords(['git', 'pool', 'now'], ['git', 'pull', 'now']) // [0, -1, 2]
 */
export function keptWords(previous: readonly string[], next: readonly string[]): number[] {
  const before = previous.map(plain)
  const after = next.map(plain)
  // How many words both have in common, in order, from each pair of places on.
  const common = Array.from({ length: before.length + 1 }, () =>
    new Array<number>(after.length + 1).fill(0),
  )
  const from = (old: number, place: number) => common[old]?.[place] ?? 0
  for (let old = before.length - 1; old >= 0; old--) {
    for (let place = after.length - 1; place >= 0; place--) {
      const row = common[old]
      if (!row) continue
      const isSame = before[old] === after[place]
      row[place] = isSame
        ? from(old + 1, place + 1) + 1
        : Math.max(from(old + 1, place), from(old, place + 1))
    }
  }
  let old = 0
  return after.map((word, place) => {
    while (old < before.length && before[old] !== word && from(old + 1, place) >= from(old, place))
      old++
    if (old < before.length && before[old] === word) return old++
    return -1
  })
}

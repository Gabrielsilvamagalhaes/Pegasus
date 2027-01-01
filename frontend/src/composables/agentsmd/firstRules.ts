/** A line of an AGENTS.md. */
export interface RuleLine {
  text: string
  isHeading: boolean
}

/**
 * The first lines of an AGENTS.md that say something, to show what is in it.
 *
 * @example firstRules('# web-1\n\n- No restarts.', 5) // two lines, the first a heading
 */
export function firstRules(text: string, count: number): RuleLine[] {
  return text
    .split('\n')
    .map((line) => line.trimEnd())
    .filter((line) => line !== '')
    .slice(0, count)
    .map((line) => ({ text: line, isHeading: /^#{1,6}\s/.test(line) }))
}

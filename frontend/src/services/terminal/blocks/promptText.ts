/** `$`, `#` and signs that only prompts end with. `##` is the progress of a download. */
const signs = /(?:^|[^#])#\s?$|[$❯»λ✗]\s?$/
/** The one of zsh. `45%` is progress. */
const percent = /(?:^|[^\d\s])\s*%\s?$/
/** `>` ends a line that goes on, and the prompts of databases too, so it takes more to tell. */
const arrowBehindPlace = /[@~/:].*>\s?$/
/** oh-my-zsh starts its prompt with a sign and ends it with a name. */
const arrowAhead = /^➜\s+\S.*\s$/

const promptEnds = [signs, percent, arrowBehindPlace, arrowAhead]

/**
 * Tells whether the text before the cursor looks like the prompt of a shell. Is for shells
 * without integration, which do not say so themselves.
 *
 * @example if (looksLikePrompt('app@web:~$ ')) noteNestedPrompt()
 */
export function looksLikePrompt(text: string): boolean {
  return promptEnds.some((end) => end.test(text))
}

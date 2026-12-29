/**
 * What is left to type of the latest command that starts with `line`, or an empty text.
 * `commands` has the latest first.
 *
 * @example suggestedRest(['docker ps -a', 'df -h'], 'do') // 'cker ps -a'
 */
export function suggestedRest(commands: readonly string[], line: string): string {
  if (!line.trim()) return ''
  const command = commands.find((known) => known.length > line.length && known.startsWith(line))
  return command?.slice(line.length) ?? ''
}

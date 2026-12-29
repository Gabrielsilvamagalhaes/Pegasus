const units = ['', 'K', 'M', 'G', 'T'] as const

function scaled(bytes: number): { amount: string; unit: string } {
  const step = Math.min(Math.floor(Math.log2(Math.max(bytes, 1)) / 10), units.length - 1)
  const amount = step === 0 ? String(bytes) : (bytes / 1024 ** step).toFixed(1)
  return { amount, unit: units[step] ?? '' }
}

/**
 * A size for a narrow column, in the units of `ls -h`.
 *
 * @example shortSize(1_500) // '1.5K'
 */
export function shortSize(bytes: number): string {
  const { amount, unit } = scaled(bytes)
  return amount + unit
}

/**
 * A size for a sentence.
 *
 * @example longSize(1_500) // '1.5 KB'
 */
export function longSize(bytes: number): string {
  const { amount, unit } = scaled(bytes)
  return unit ? `${amount} ${unit}B` : `${amount} bytes`
}

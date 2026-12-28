import type { UpdateState } from '../../types/update/update'

/**
 * How much of the download arrived, from 0 to 100.
 *
 * @example downloadedPercent({ ...state, receivedBytes: 5, sizeBytes: 10 }) // 50
 */
export function downloadedPercent({ receivedBytes, sizeBytes }: UpdateState): number {
  return sizeBytes > 0 ? Math.floor((receivedBytes * 100) / sizeBytes) : 0
}

/**
 * Writes a size in megabytes, as GitHub shows it.
 *
 * @example megabytes(10_647_022) // "10.6"
 */
export function megabytes(bytes: number): string {
  return (bytes / 1_000_000).toFixed(1)
}

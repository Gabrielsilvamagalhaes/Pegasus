/** Milliseconds before each new try, and before every one after those. */
const firstWaits = [2_000, 5_000, 10_000, 20_000] as const
const laterWait = 30_000

/** For how long a server may not answer before Pegasus leaves it alone. */
export const retryPatience = 30 * 60_000

/** How often the system is not believed when it says that there is no network. */
export const offlineCheckWait = 30_000

/**
 * How long to wait after the server did not answer `tries` times in a row.
 *
 * @example waitAfter(1) // 2000
 */
export function waitAfter(tries: number): number {
  return firstWaits[tries - 1] ?? laterWait
}

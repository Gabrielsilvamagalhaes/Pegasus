import type { SpeechModel } from '../../types/dictation/dictation'

/**
 * How much of a model arrived, from 0 to 100.
 *
 * @example receivedPercent({ ...model, receivedBytes: 5, sizeBytes: 10 }) // 50
 */
export function receivedPercent({ receivedBytes, sizeBytes }: SpeechModel): number {
  return sizeBytes > 0 ? Math.floor((receivedBytes * 100) / sizeBytes) : 0
}

/**
 * Writes a size in whole megabytes, as the failures of a download do.
 *
 * @example wholeMegabytes(574_041_195) // 574
 */
export function wholeMegabytes(bytes: number): number {
  return Math.floor(bytes / 1_000_000)
}

/**
 * Writes how long a short phrase takes in whole seconds, at least one.
 *
 * @example phraseSeconds({ ...model, phraseMilliseconds: 1900 }) // 2
 */
export function phraseSeconds({ phraseMilliseconds }: SpeechModel): number {
  return Math.max(1, Math.round(phraseMilliseconds / 1000))
}

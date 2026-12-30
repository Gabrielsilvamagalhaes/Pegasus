import { onScopeDispose, type Ref, ref, watch } from 'vue'
import type { DictationService } from '../../services/dictation/dictationService'
import type { DictationStep } from './useDictation'

/** What it takes to write while the user speaks. */
export interface SpokenSoFarTerms {
  step: Readonly<Ref<DictationStep>>
  language: () => string
  /** Whether this computer writes fast enough. */
  isFast: () => boolean
}

/** Between two texts, so that silence does not keep the computer busy. */
const pause = 150

/**
 * What the user said until now, written again and again while they speak. It stays there
 * until the final text comes, and is empty where the computer is too slow. Without it the
 * dictation still works, so a failure only ends it.
 *
 * @example const spoken = useSpokenSoFar(service, { step, language, isFast })
 */
export function useSpokenSoFar(
  service: DictationService | null,
  terms: SpokenSoFarTerms,
): Readonly<Ref<string>> {
  const spoken = ref('')
  let timer: ReturnType<typeof setTimeout> | undefined
  /** An answer to an earlier dictation counts for nothing. */
  let run = 0

  async function write(source: DictationService, current: number): Promise<void> {
    try {
      const text = await source.soFar(terms.language())
      if (current !== run) return
      spoken.value = text
      timer = setTimeout(() => void write(source, current), pause)
    } catch (error) {
      if (current !== run) return
      console.info(JSON.stringify({ event: 'dictation_draft_ended', reason: String(error) }))
    }
  }
  function stop(): void {
    clearTimeout(timer)
    run += 1
  }
  watch(
    terms.step,
    (step) => {
      stop()
      if (step !== 'writing') spoken.value = ''
      if (step === 'listening' && service && terms.isFast()) void write(service, run)
    },
    { flush: 'sync' },
  )
  onScopeDispose(stop)
  return spoken
}

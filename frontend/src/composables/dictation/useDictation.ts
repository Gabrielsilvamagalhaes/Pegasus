import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DictationService } from '../../services/dictation/dictationService'

/** Where a dictation is. `idle` is when there is none. */
export type DictationStep = 'idle' | 'starting' | 'listening' | 'writing' | 'failed'

/** What a dictation needs to know from outside. */
export interface DictationTerms {
  language: () => string
  /** After this it stops to listen by itself. */
  longestSeconds: () => number
  /** Gets what was said. */
  onText: (text: string) => void
}

/** One dictation at a time, from the microphone to the text. */
export interface Dictation {
  step: Readonly<Ref<DictationStep>>
  /** How long it has been listening. */
  seconds: Readonly<Ref<number>>
  /** How loud the voice is, from 0 to 1. */
  level: Readonly<Ref<number>>
  /** Why it is `failed`. */
  failure: Readonly<ShallowRef<CallFailure | null>>
  start(): Promise<void>
  finish(): Promise<void>
  cancel(): void
}

/**
 * Takes the user from speaking to text. It cancels when the scope ends, so that no
 * microphone stays on behind a closed chat.
 *
 * @example const { step, start } = useDictation(service, { language, longestSeconds, onText })
 */
export function useDictation(service: DictationService | null, terms: DictationTerms): Dictation {
  const step = ref<DictationStep>('idle')
  const seconds = ref(0)
  const level = ref(0)
  const failure = shallowRef<CallFailure | null>(null)
  let clock: ReturnType<typeof setInterval> | undefined
  /** An answer to an earlier dictation, which was canceled, counts for nothing. */
  let run = 0

  function enter(next: DictationStep): void {
    clearInterval(clock)
    step.value = next
    level.value = 0
  }
  function fail(error: unknown): void {
    failure.value = readCallFailure(error)
    enter('failed')
  }
  function turnOff(): void {
    service?.cancel().catch((error: unknown) => {
      console.info(JSON.stringify({ event: 'dictation_not_canceled', reason: String(error) }))
    })
  }
  function tick(): void {
    seconds.value += 1
    if (seconds.value >= terms.longestSeconds()) void finish()
  }
  async function start(): Promise<void> {
    if (!service || !['idle', 'failed'].includes(step.value)) return
    run += 1
    const current = run
    seconds.value = 0
    enter('starting')
    try {
      await service.start()
      if (current !== run) {
        // The cancel may have overtaken the start: no microphone stays on unseen.
        if (step.value === 'idle') turnOff()
        return
      }
      enter('listening')
      clock = setInterval(tick, 1000)
    } catch (error) {
      if (current === run) fail(error)
    }
  }
  async function finish(): Promise<void> {
    if (!service || step.value !== 'listening') return
    const current = run
    enter('writing')
    try {
      const text = await service.finish(terms.language())
      if (current !== run) return
      enter('idle')
      terms.onText(text)
    } catch (error) {
      if (current === run) fail(error)
    }
  }
  function cancel(): void {
    const isRunning = step.value !== 'idle' && step.value !== 'failed'
    run += 1
    enter('idle')
    if (isRunning) turnOff()
  }

  const stopLevels = service?.onLevel((heard) => {
    if (step.value === 'listening') level.value = heard
  })
  onScopeDispose(() => {
    stopLevels?.()
    cancel()
  })
  return { step, seconds, level, failure, start, finish, cancel }
}

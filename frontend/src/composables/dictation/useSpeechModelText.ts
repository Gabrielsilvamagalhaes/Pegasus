import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SpeechModel } from '../../types/dictation/dictation'
import { useFailureText } from '../useFailureText'
import { phraseSeconds, wholeMegabytes } from './speechModelSize'

/** The engine for which the processor is enough. */
const processorEngine = 'transcribe.cpp'

/** What the settings say about a model. */
export interface SpeechModelText {
  /** Which file it is, and what runs it. */
  about: ComputedRef<string>
  status: ComputedRef<string>
  /** The name of the button that brings the model here. */
  download: ComputedRef<string>
}

/**
 * Writes what a model is, what it is at, and what can be done about it.
 *
 * @example const { status, download } = useSpeechModelText(() => props.model)
 */
export function useSpeechModelText(model: () => SpeechModel): SpeechModelText {
  const { t } = useI18n()
  const textOf = useFailureText()

  function readyText(ready: SpeechModel): string {
    if (!ready.phraseMilliseconds) return t('dictation.models.ready')
    return t(
      ready.isSlow ? 'dictation.models.readySlow' : 'dictation.models.readyTime',
      phraseSeconds(ready),
    )
  }
  const about = computed(() => {
    const { engine, version } = model()
    const key = engine === processorEngine ? 'aboutProcessor' : 'about'
    return t(`dictation.models.${key}`, { engine, version })
  })
  const status = computed(() => {
    const { failure, phase, isSlow, receivedBytes, sizeBytes } = model()
    if (failure) return textOf(failure)
    if (phase === 'ready') return readyText(model())
    const sizes = { received: wholeMegabytes(receivedBytes), size: wholeMegabytes(sizeBytes) }
    if (phase === 'absent' && isSlow) return t('dictation.models.absentSlow', sizes)
    return t(`dictation.models.${phase}`, sizes)
  })
  const download = computed(() => {
    const { failure, phase, isSlow } = model()
    if (phase === 'partial') return t('dictation.models.continue')
    if (failure) return t('dictation.models.again')
    return t(isSlow ? 'dictation.models.downloadAnyway' : 'dictation.models.download')
  })
  return { about, status, download }
}

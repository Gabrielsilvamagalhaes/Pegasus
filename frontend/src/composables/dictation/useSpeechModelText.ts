import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SpeechModel } from '../../types/dictation/dictation'
import { useFailureText } from '../useFailureText'
import { phraseSeconds, wholeMegabytes } from './speechModelSize'

/** What the settings say about a model. */
export interface SpeechModelText {
  status: ComputedRef<string>
  /** The name of the button that brings the model here. */
  download: ComputedRef<string>
}

/**
 * Writes what a model is at, and what can be done about it.
 *
 * @example const { status, download } = useSpeechModelText(() => props.model, () => props.isSlow)
 */
export function useSpeechModelText(
  model: () => SpeechModel,
  isSlow: () => boolean,
): SpeechModelText {
  const { t } = useI18n()
  const textOf = useFailureText()

  function readyText(ready: SpeechModel): string {
    if (!ready.phraseMilliseconds) return t('dictation.models.ready')
    return t(
      isSlow() ? 'dictation.models.readySlow' : 'dictation.models.readyTime',
      phraseSeconds(ready),
    )
  }
  const status = computed(() => {
    const { failure, phase, receivedBytes, sizeBytes } = model()
    if (failure) return textOf(failure)
    if (phase === 'ready') return readyText(model())
    const sizes = { received: wholeMegabytes(receivedBytes), size: wholeMegabytes(sizeBytes) }
    return t(`dictation.models.${phase}`, sizes)
  })
  const download = computed(() => {
    const { failure, phase } = model()
    if (phase === 'partial') return t('dictation.models.continue')
    if (failure) return t('dictation.models.again')
    return t(isSlow() ? 'dictation.models.downloadAnyway' : 'dictation.models.download')
  })
  return { status, download }
}

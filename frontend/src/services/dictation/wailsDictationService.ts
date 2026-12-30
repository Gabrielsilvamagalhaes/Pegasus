import {
  type DictationState,
  type SpeechModel,
  speechModelPhases,
} from '../../types/dictation/dictation'
import type { CallFailure } from '../callFailure'
import type { DictationService } from './dictationService'

/** As the backend sends it: the generated types are wider than `SpeechModel`. */
export type SentSpeechModel = Omit<SpeechModel, 'phase' | 'failure' | 'languages'> & {
  phase: string
  languages: string[] | null
  failure:
    | (Omit<CallFailure, 'params'> & { params?: Record<string, string | undefined> | null })
    | null
}

/** As the backend sends it: the list may be null. */
export type SentDictationState = Omit<DictationState, 'models'> & {
  models: SentSpeechModel[] | null
}

/** The functions Wails generates for DictationService in internal/app. */
export interface DictationBindings {
  DictationState(): PromiseLike<SentDictationState>
  DownloadSpeechModel(id: string): PromiseLike<void>
  CancelSpeechModelDownload(id: string): PromiseLike<void>
  RemoveSpeechModel(id: string): PromiseLike<void>
  UseSpeechModel(id: string): PromiseLike<void>
  StartDictation(): PromiseLike<void>
  DictationSoFar(language: string): PromiseLike<string>
  FinishDictation(language: string): PromiseLike<string>
  CancelDictation(): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface DictationEventSource {
  On(name: 'dictation:changed', listener: () => void): () => void
  On(name: 'dictation:level', listener: (event: { data: number }) => void): () => void
}

function readModel(sent: SentSpeechModel): SpeechModel {
  const phase = speechModelPhases.find((known) => known === sent.phase) ?? 'absent'
  const model = { ...sent, phase, languages: sent.languages ?? [] }
  if (!sent.failure) return { ...model, failure: null }
  const { code, detail, params } = sent.failure
  const texts = Object.entries(params ?? {}).map(([name, value]) => [name, value ?? ''])
  return { ...model, failure: { code, detail, params: Object.fromEntries(texts) } }
}

/**
 * Creates the DictationService that talks to the Go backend.
 *
 * @example createWailsDictationService(dictationBindings, Events)
 */
export function createWailsDictationService(
  bindings: DictationBindings,
  events: DictationEventSource,
): DictationService {
  return {
    state: async () => {
      const sent = await bindings.DictationState()
      const models = (sent.models ?? []).map(readModel)
      return { ...sent, models }
    },
    onChanged: (listener) => events.On('dictation:changed', () => listener()),
    download: async (modelId) => bindings.DownloadSpeechModel(modelId),
    cancelDownload: async (modelId) => bindings.CancelSpeechModelDownload(modelId),
    remove: async (modelId) => bindings.RemoveSpeechModel(modelId),
    use: async (modelId) => bindings.UseSpeechModel(modelId),
    start: async () => bindings.StartDictation(),
    onLevel: (listener) => events.On('dictation:level', ({ data }) => listener(data)),
    soFar: async (language) => bindings.DictationSoFar(language),
    finish: async (language) => bindings.FinishDictation(language),
    cancel: async () => bindings.CancelDictation(),
  }
}

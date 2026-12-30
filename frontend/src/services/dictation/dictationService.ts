import type { InjectionKey } from 'vue'
import type { DictationState } from '../../types/dictation/dictation'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * Speech to text on this computer. Every call rejects with an error `readCallFailure`
 * understands. `download` returns at once: the state tells the rest.
 */
export interface DictationService {
  state(): Promise<DictationState>
  /** Tells that `state` may answer something else from now on. */
  onChanged(listener: () => void): Unsubscribe
  /** Starts a download, or goes on with one that ended early. */
  download(modelId: string): Promise<void>
  /** Stops a download and forgets what arrived. */
  cancelDownload(modelId: string): Promise<void>
  remove(modelId: string): Promise<void>
  use(modelId: string): Promise<void>
  /** Listens to the microphone. It resolves once sound arrives. */
  start(): Promise<void>
  /** Hears how loud the voice is, from 0 to 1. */
  onLevel(listener: (level: number) => void): Unsubscribe
  /** What was said until now, while it goes on listening. The last words may change. */
  soFar(language: string): Promise<string>
  /** Stops to listen, and resolves with what was said in `language`. */
  finish(language: string): Promise<string>
  /** Drops what was said, also while it is being written down. */
  cancel(): Promise<void>
}

/**
 * Injects the dictation service.
 *
 * @example const service = inject(dictationServiceKey, null)
 */
export const dictationServiceKey: InjectionKey<DictationService> = Symbol('DictationService')

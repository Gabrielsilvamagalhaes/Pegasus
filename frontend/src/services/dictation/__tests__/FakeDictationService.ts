import type { DictationState, SpeechModel } from '../../../types/dictation/dictation'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { DictationService } from '../dictationService'

/** Whisper turbo, not downloaded yet. */
export function speechModel(changes: Partial<SpeechModel> = {}): SpeechModel {
  return {
    id: 'turbo',
    name: 'Whisper large-v3-turbo',
    version: 'q5_0',
    engine: 'whisper.cpp',
    languages: ['en', 'pt', 'es'],
    isSlow: false,
    phase: 'absent',
    sizeBytes: 574_041_195,
    receivedBytes: 0,
    phraseMilliseconds: 0,
    isInUse: false,
    failure: null,
    ...changes,
  }
}

/** The same model, downloaded and in use. */
export function readyModel(changes: Partial<SpeechModel> = {}): SpeechModel {
  return speechModel({ phase: 'ready', phraseMilliseconds: 1900, isInUse: true, ...changes })
}

/** A backend in memory. `failures` rejects the call of that name. */
export class FakeDictationService implements DictationService {
  failures: Partial<Record<keyof DictationService, Error>> = {}
  calls: string[] = []
  /** What `finish` resolves with. */
  said = 'git pull'
  /** What `soFar` resolves with, and for which language it was last asked. */
  heardSoFar = ''
  draftLanguage = ''
  /** While it is set, `start` and `finish` wait for it. */
  hold: Promise<void> | null = null
  private changeListeners = new Set<() => void>()
  private levelListeners = new Set<(level: number) => void>()
  private current: DictationState

  constructor(models: SpeechModel[] = [readyModel()], changes: Partial<DictationState> = {}) {
    this.current = {
      isInstalled: true,
      longestSeconds: 120,
      models,
      ...changes,
    }
  }

  async state(): Promise<DictationState> {
    if (this.failures.state) throw this.failures.state
    return this.current
  }

  onChanged(listener: () => void): Unsubscribe {
    this.changeListeners.add(listener)
    return () => this.changeListeners.delete(listener)
  }

  onLevel(listener: (level: number) => void): Unsubscribe {
    this.levelListeners.add(listener)
    return () => this.levelListeners.delete(listener)
  }

  /** Plays a change in the backend. */
  become(changes: Partial<DictationState>): void {
    this.current = { ...this.current, ...changes }
    for (const listener of this.changeListeners) listener()
  }

  /** Plays a voice as loud as `level`. */
  hear(level: number): void {
    for (const listener of this.levelListeners) listener(level)
  }

  get listening(): number {
    return this.changeListeners.size + this.levelListeners.size
  }

  download = (modelId: string) => this.record('download', modelId)
  cancelDownload = (modelId: string) => this.record('cancelDownload', modelId)
  remove = (modelId: string) => this.record('remove', modelId)
  use = (modelId: string) => this.record('use', modelId)
  cancel = () => this.record('cancel')

  async start(): Promise<void> {
    await this.record('start')
    await this.hold
  }

  // Not among the calls: it is asked again and again.
  async soFar(language: string): Promise<string> {
    this.draftLanguage = language
    if (this.failures.soFar) throw this.failures.soFar
    return this.heardSoFar
  }

  async finish(language: string): Promise<string> {
    await this.record('finish', language)
    await this.hold
    return this.said
  }

  private async record(call: keyof DictationService, ...sent: string[]): Promise<void> {
    this.calls.push([call, ...sent].join(' '))
    const failure = this.failures[call]
    if (failure) throw failure
  }
}

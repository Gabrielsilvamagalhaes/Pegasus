import type { CallFailure } from '../../services/callFailure'

/** What a speech model can be at on this computer. A `partial` download can go on. */
export const speechModelPhases = ['absent', 'partial', 'downloading', 'measuring', 'ready'] as const

/** One of `speechModelPhases`. */
export type SpeechModelPhase = (typeof speechModelPhases)[number]

/** A model that turns speech into text. */
export interface SpeechModel {
  id: string
  name: string
  /** Tells apart files of one model, such as how it was compressed. */
  version: string
  /** The program that runs it. */
  engine: string
  /** ISO 639-1 codes of what it understands. */
  languages: string[]
  /** Whether this computer lacks the graphics card that it needs. */
  isSlow: boolean
  phase: SpeechModelPhase
  sizeBytes: number
  receivedBytes: number
  /** How long a short phrase takes on this computer, 0 when that is not known. */
  phraseMilliseconds: number
  isInUse: boolean
  /** Why the last step failed. */
  failure: CallFailure | null
}

/** What there is to show about dictation. */
export interface DictationState {
  /** Whether this build came with an engine that runs models. */
  isInstalled: boolean
  /** After this Pegasus stops to listen. */
  longestSeconds: number
  models: SpeechModel[]
}

/** What moves with the voice while Pegasus listens. */
export const voiceAnimations = ['wave', 'bars'] as const

/** One of `voiceAnimations`. */
export type VoiceAnimation = (typeof voiceAnimations)[number]

/** How the user wants dictation to be. */
export interface DictationPreferences {
  /** ISO 639-1 code of the language they speak. */
  language: string
  animation: VoiceAnimation
}

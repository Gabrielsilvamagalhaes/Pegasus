import { type ComputedRef, computed, type Ref } from 'vue'
import type { DictationPreferencesStorage } from '../../services/dictation/dictationPreferencesStorage'
import type { DictationService } from '../../services/dictation/dictationService'
import { useDictationPreferencesStore } from '../../stores/dictation/useDictationPreferencesStore'
import { useSpeechModelsStore } from '../../stores/dictation/useSpeechModelsStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { SpeechModel, VoiceAnimation } from '../../types/dictation/dictation'
import { useFailureText } from '../useFailureText'
import { spokenLanguage } from './spokenLanguage'
import { type DictatedDraft, useDictatedDraft } from './useDictatedDraft'
import { useDictateShortcut } from './useDictateShortcut'
import { type DictationStep, useDictation } from './useDictation'
import { useSpokenSoFar } from './useSpokenSoFar'

/** What the panel shows while the user speaks. */
export interface DictationPanelState {
  step: DictationStep
  seconds: number
  level: number
  /** What was said until now, or null when it is only written at the end. */
  spoken: string | null
  animation: VoiceAnimation
  model: SpeechModel | null
  failureText: string
}

/** Dictation in the composer of the chat. */
export interface ComposerDictation extends Pick<DictatedDraft, 'checks' | 'select'> {
  /** Whether there is a model to write speech down with. */
  isOffered: ComputedRef<boolean>
  /** Whether the panel stands in place of the field. */
  isOpen: ComputedRef<boolean>
  panel: ComputedRef<DictationPanelState>
  start(): Promise<void>
  finish(): Promise<void>
  cancel(): void
}

/** What a dictation lasts at most while the backend has not said it. */
const usualLongest = 120

/** Where a phrase takes longer than this, in milliseconds, no text comes while speaking. */
const longestLivePhrase = 5000

/**
 * Lets the user speak instead of type. What was said joins the draft, and the field has
 * the focus again.
 *
 * @example const { isOffered, start } = useComposerDictation(service, storage, draft, field)
 */
export function useComposerDictation(
  service: DictationService | null,
  storage: DictationPreferencesStorage | null,
  draft: Ref<string>,
  field: Readonly<Ref<HTMLTextAreaElement | null>>,
): ComposerDictation {
  const preferences = useDictationPreferencesStore()
  preferences.keepIn(storage)
  const models = service && useSpeechModelsStore().modelsOf(service)
  const chatPanel = useChatPanelStore()
  const textOf = useFailureText()
  const { checks, add, select } = useDictatedDraft(draft, field)

  /** The field takes it by itself, unless a secret is asked for: see useChatFieldFocus. */
  const giveFocusBack = () => {
    chatPanel.isFieldWanted = true
  }
  const language = () =>
    spokenLanguage(preferences.chosen.language, models?.state.value?.languages ?? [])
  const { step, seconds, level, failure, ...dictation } = useDictation(service, {
    language,
    longestSeconds: () => models?.state.value?.longestSeconds ?? usualLongest,
    onText: (text) => {
      add(text)
      giveFocusBack()
    },
  })
  const isFast = computed(
    () =>
      Boolean(models?.state.value?.hasGraphicsCard) &&
      (models?.inUse.value?.phraseMilliseconds ?? 0) <= longestLivePhrase,
  )
  const spoken = useSpokenSoFar(service, { step, language, isFast: () => isFast.value })
  const isOffered = computed(() => Boolean(models?.state.value?.isInstalled && models.inUse.value))
  useDictateShortcut({
    step,
    isKnown: () => !models || models.state.value !== null,
    isOffered: () => isOffered.value,
    start: dictation.start,
    finish: dictation.finish,
  })
  return {
    checks,
    select,
    isOffered,
    isOpen: computed(() => step.value !== 'idle'),
    panel: computed(() => ({
      step: step.value,
      seconds: seconds.value,
      level: level.value,
      spoken: isFast.value ? spoken.value : null,
      animation: preferences.chosen.animation,
      model: models?.inUse.value ?? null,
      failureText: failure.value ? textOf(failure.value) : '',
    })),
    start: dictation.start,
    finish: dictation.finish,
    cancel: () => {
      dictation.cancel()
      giveFocusBack()
    },
  }
}

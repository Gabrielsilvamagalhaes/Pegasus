import { type ComputedRef, computed, nextTick, type Ref, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DictationPreferencesStorage } from '../../services/dictation/dictationPreferencesStorage'
import type { DictationService } from '../../services/dictation/dictationService'
import { useDictationPreferencesStore } from '../../stores/dictation/useDictationPreferencesStore'
import { useSpeechModelsStore } from '../../stores/dictation/useSpeechModelsStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { VoiceAnimation } from '../../types/dictation/dictation'
import { useFailureText } from '../useFailureText'
import { phraseSeconds } from './speechModelSize'
import { spokenLanguage } from './spokenLanguage'
import { type DictatedDraft, useDictatedDraft } from './useDictatedDraft'
import { useDictateShortcut } from './useDictateShortcut'
import { type DictationStep, useDictation } from './useDictation'
import { useSpokenSoFar } from './useSpokenSoFar'

/** What the composer shows while the user speaks. */
export interface ComposerVoice {
  step: DictationStep
  level: number
  /** What was said until now, or null when it is only written at the end. */
  spoken: string | null
  animation: VoiceAnimation
  /** How long the text takes, or empty where it is there at once. */
  waitText: string
  failureText: string
}

/** Dictation in the composer of the chat. */
export interface ComposerDictation extends Pick<DictatedDraft, 'checks' | 'corrected' | 'select'> {
  /** Whether there is a model to write speech down with. */
  isOffered: ComputedRef<boolean>
  /** Whether the microphone is on, or about to be. */
  isHearing: ComputedRef<boolean>
  /** Whether the message goes out once the last words are written. */
  isSendWanted: Readonly<Ref<boolean>>
  voice: ComputedRef<ComposerVoice>
  start(): Promise<void>
  finish(): Promise<void>
  /** Drops what is being said, or is still being corrected. */
  cancel(): void
  /** Calls `send` with everything that was said in the draft. */
  sendAll(send: () => void): void
}

/** What a dictation lasts at most while the backend has not said it. */
const usualLongest = 120

/** Where a phrase takes longer than this, in milliseconds, no text comes while speaking. */
const longestLivePhrase = 5000

/** A wait shorter than this, in seconds, needs no warning. */
const longWait = 5

/**
 * Lets the user speak instead of type. What was said joins the draft as soon as they
 * finish, and the field has the focus again. A better text takes its place later.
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
  const { t } = useI18n()
  const dictated = useDictatedDraft(draft, field)
  const isSendWanted = ref(false)
  let send = () => {}

  /** The field takes it by itself, unless a secret is asked for: see useChatFieldFocus. */
  const giveFocusBack = () => {
    chatPanel.isFieldWanted = true
  }
  const model = computed(() => models?.inUse.value ?? null)
  const language = () => spokenLanguage(preferences.chosen.language, model.value?.languages ?? [])
  const { step, level, failure, ...dictation } = useDictation(service, {
    language,
    longestSeconds: () => models?.state.value?.longestSeconds ?? usualLongest,
    onText: (text) => {
      dictated.correct(text)
      void sendWanted()
    },
  })
  const isFast = computed(
    () =>
      model.value !== null &&
      !model.value.isSlow &&
      model.value.phraseMilliseconds <= longestLivePhrase,
  )
  const spoken = useSpokenSoFar(service, { step, language, isFast: () => isFast.value })
  watch(
    step,
    (next) => {
      if (next === 'starting' || next === 'failed') isSendWanted.value = false
      // The field is free at once, with what is there by now.
      if (next === 'writing') dictated.insert(spoken.value)
      if (next === 'writing' || next === 'failed') giveFocusBack()
    },
    { flush: 'sync' },
  )
  /** The parent has the text of the draft only after the next update. */
  async function sendWanted(): Promise<void> {
    if (!isSendWanted.value) return
    await nextTick()
    isSendWanted.value = false
    send()
  }
  function cancel(): void {
    isSendWanted.value = false
    dictation.cancel()
    giveFocusBack()
  }
  const isOffered = computed(() => Boolean(models?.state.value?.isInstalled && model.value))
  const waitText = computed(() => {
    const wait = model.value ? phraseSeconds(model.value) : 0
    return step.value === 'writing' && wait > longWait ? t('dictation.writingTime', wait) : ''
  })
  useDictateShortcut({
    step,
    isKnown: () => !models || models.state.value !== null,
    isOffered: () => isOffered.value,
    start: dictation.start,
    finish: dictation.finish,
  })
  return {
    checks: dictated.checks,
    corrected: dictated.corrected,
    select: dictated.select,
    isOffered,
    isHearing: computed(() => step.value === 'starting' || step.value === 'listening'),
    isSendWanted,
    voice: computed(() => ({
      step: step.value,
      level: level.value,
      spoken: isFast.value ? spoken.value : null,
      animation: preferences.chosen.animation,
      waitText: waitText.value,
      failureText: step.value === 'failed' && failure.value ? textOf(failure.value) : '',
    })),
    start: dictation.start,
    finish: dictation.finish,
    cancel,
    sendAll: (sendDraft) => {
      if (step.value === 'listening') {
        isSendWanted.value = true
        send = sendDraft
        void dictation.finish()
        return
      }
      // What the user reads is what they send, also when a better text is on its way.
      if (step.value === 'writing') cancel()
      sendDraft()
    },
  }
}

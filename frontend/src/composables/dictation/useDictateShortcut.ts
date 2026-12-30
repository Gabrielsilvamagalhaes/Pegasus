import { type Ref, watch } from 'vue'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { DictationStep } from './useDictation'

/** What the keys of the dictation can do. */
export interface DictateShortcutTerms {
  step: Readonly<Ref<DictationStep>>
  /** Whether it is known by now if there is a model. */
  isKnown: () => boolean
  isOffered: () => boolean
  start(): Promise<void>
  finish(): Promise<void>
}

/**
 * Does what the keys of the dictation ask for: they start it, and pressed again they
 * finish it. Without a model they lead to where one is downloaded.
 *
 * @example useDictateShortcut({ step, isKnown, isOffered, start, finish })
 */
export function useDictateShortcut(terms: DictateShortcutTerms): void {
  const chatPanel = useChatPanelStore()
  const settings = useSettingsStore()
  function onDictateKeys(): void {
    if (!terms.isOffered()) settings.open('preferences')
    else if (terms.step.value === 'listening') void terms.finish()
    else void terms.start()
  }
  watch(
    () => chatPanel.isDictationWanted && terms.isKnown(),
    (isDue) => {
      if (!isDue) return
      chatPanel.isDictationWanted = false
      onDictateKeys()
    },
    { immediate: true },
  )
}

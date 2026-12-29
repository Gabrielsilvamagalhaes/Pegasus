import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ShortcutVerdict } from '../../services/shortcuts/shortcutVerdict'
import type { KeyCombination } from '../../types/shortcuts/shortcut'

/**
 * Says what to press next, and then what saving the keys means.
 *
 * @example const text = useVerdictText(recorder.verdict, recorder.keys, recorder.combination)
 */
export function useVerdictText(
  verdict: ComputedRef<ShortcutVerdict | null>,
  keys: ComputedRef<readonly string[]>,
  combination: ComputedRef<KeyCombination | null>,
): ComputedRef<string> {
  const { t } = useI18n()
  return computed(() => {
    const judged = verdict.value
    if (!judged) return t(`shortcuts.recorder.${keys.value.length ? 'oneMore' : 'hint'}`)
    if (judged.kind !== 'taken') {
      return t(`shortcuts.verdict.${judged.kind}`, { keys: combination.value })
    }
    const owner = t(`shortcuts.actions.${judged.owner}`)
    return t(`shortcuts.verdict.${judged.isOnlyOne ? 'takenOnly' : 'taken'}`, { owner })
  })
}

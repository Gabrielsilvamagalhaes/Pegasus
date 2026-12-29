import { nextTick, onMounted, type Ref, watch } from 'vue'
import { isFieldInUse } from '../../services/credentials/fieldInUse'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'

/**
 * Gives the field of the chat the focus when the user opened the chat to write. When the
 * field comes by itself, as after signing in, it leaves a field and a terminal alone, and
 * a secret that is being asked for always goes first.
 *
 * @example useChatFieldFocus(useTemplateRef('field'))
 */
export function useChatFieldFocus(field: Readonly<Ref<HTMLElement | null>>): void {
  const panel = useChatPanelStore()
  const secrets = useSecretEntryStore()

  async function takeFocus(): Promise<void> {
    panel.isFieldWanted = false
    await nextTick()
    if (!secrets.held) field.value?.focus()
  }
  onMounted(() => {
    if (panel.isFieldWanted || !isFieldInUse()) void takeFocus()
  })
  watch(
    () => panel.isFieldWanted,
    (isWanted) => {
      if (isWanted) void takeFocus()
    },
  )
}

<script setup lang="ts">
import { inject, onBeforeUnmount, onMounted, useTemplateRef, watch } from 'vue'
import { useUsedCommands } from '../../composables/commandhistory/useUsedCommands'
import { useLossNote } from '../../composables/reconnect/useLossNote'
import { useBlockTexts } from '../../composables/terminal/useBlockTexts'
import { useKeyboardArrival } from '../../composables/terminal/useKeyboardArrival'
import { useTerminalFontSize } from '../../composables/terminal/useTerminalFontSize'
import { type AttachedTerminal, useTerminalStream } from '../../composables/terminal/useTerminalStream'
import { commandHistoryServiceKey } from '../../services/commandhistory/commandHistoryService'
import { isFieldInUse, isTerminalFocused } from '../../services/credentials/fieldInUse'
import { injectRequired } from '../../services/injectRequired'
import { fontSizeStorageKey } from '../../services/terminal/fontSizeStorage'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import { terminalPreferencesStorageKey } from '../../services/terminal/terminalPreferencesStorage'
import { terminalScreenKey } from '../../services/terminal/terminalScreen'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useFontStore } from '../../stores/fonts/useFontStore'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import { useSessionDirectoryStore } from '../../stores/terminal/useSessionDirectoryStore'
import { useTerminalPreferencesStore } from '../../stores/terminal/useTerminalPreferencesStore'
import { useTerminalSizeStore } from '../../stores/terminal/useTerminalSizeStore'
import { useThemeStore } from '../../stores/themes/useThemeStore'
import type { HostId } from '../../types/hosts/host'
import type { ResumedTerminal } from '../../types/tabs/tab'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * `focused` says the keyboard belongs to this terminal. `hostId` may be empty. When the
 * session changes, `resumed` tells when the one before was lost.
 */
const props = defineProps<{
  sessionId: TerminalSessionId
  hostId: HostId
  focused: boolean
  ended?: boolean
  resumed?: ResumedTerminal
}>()

const container = useTemplateRef<HTMLElement>('container')
const fontSize = useTerminalFontSize(injectRequired(fontSizeStorageKey))
const preferences = useTerminalPreferencesStore()
preferences.load(injectRequired(terminalPreferencesStorageKey))
const themes = useThemeStore()
const fonts = useFontStore()
const directories = useSessionDirectoryStore()
const stream = useTerminalStream(
  injectRequired(terminalServiceKey),
  injectRequired(terminalScreenKey),
  {
    clipboard: injectRequired(terminalClipboardKey),
    blockTexts: useBlockTexts(),
    // Optional: a terminal without a history suggests nothing.
    commands: useUsedCommands(inject(commandHistoryServiceKey, null), props.hostId),
    onFontShortcut: fontSize.apply,
    shortcutOf: useShortcutStore().actionOf,
    copiesSelection: () => preferences.chosen.copiesSelection,
    onDirectory: directories.note,
    onSize: useTerminalSizeStore().note,
  },
)
const noteOf = useLossNote(() => props.resumed)
let attached: AttachedTerminal | null = null

// The user can also go to this terminal from one beside it, which stays on screen.
// The terminal can get the keyboard by itself, as when what covered it goes
// away: never take the focus of a field (issue #5).
function focusIfMine(): void {
  if (props.focused && (isTerminalFocused() || !isFieldInUse())) attached?.focus()
}

// A terminal can appear by itself, as on reconnection: never take a field's focus.
const arrive = useKeyboardArrival(() => {
  if (document.activeElement === null || document.activeElement === document.body) focusIfMine()
})

onMounted(() => {
  if (!container.value) return
  attached = stream.attach(container.value, props.sessionId)
  attached.setFontFamily(fonts.drawn)
  attached.setFontSize(fontSize.size())
  attached.setCursor(preferences.chosen)
  attached.setTheme(themes.shown)
  attached.setInputOn(!props.ended)
  arrive()
})
watch(fontSize.size, (pixels) => attached?.setFontSize(pixels))
watch(
  () => fonts.drawn,
  (family) => attached?.setFontFamily(family),
)
watch(
  () => preferences.chosen,
  (chosen) => attached?.setCursor(chosen),
)
watch(
  () => themes.shown,
  (theme) => attached?.setTheme(theme),
)
// A dead session takes no keys, and none of them may wait for the next one.
watch(
  () => props.ended,
  (isEnded) => attached?.setInputOn(!isEnded),
)
watch(
  () => props.sessionId,
  (id, lost) => {
    directories.forget(lost)
    void attached?.resume(id, noteOf)
    arrive()
  },
  { flush: 'post' },
)
// After the DOM update: a hidden or inert terminal cannot take the focus.
watch(() => props.focused, focusIfMine, { flush: 'post' })
onBeforeUnmount(() => {
  attached?.detach()
  directories.forget(props.sessionId)
})
</script>

<template>
  <div class="pane">
    <div ref="container" class="screen" />
  </div>
</template>

<style scoped>
/* The padding sits outside the element the terminal measures itself against. */
.pane {
  flex: 1;
  min-height: 0;
  padding: 6px 0;
  background: var(--surface);
}

.screen {
  height: 100%;
  overflow: hidden;
}
</style>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef, watch } from 'vue'
import { isFieldInUse } from '../../services/credentials/fieldInUse'
import type { EditorBuffer, EditorKit, EditorScreen } from '../../services/files/editorKit'
import { useFontStore } from '../../stores/fonts/useFontStore'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'

/** The text of the file in front. One editor is on screen, whatever file it shows. */
const props = defineProps<{
  buffer: EditorBuffer
  label: string
  active: boolean
  loadKit: () => Promise<EditorKit>
}>()
const emit = defineEmits<{ save: [] }>()

const shortcuts = useShortcutStore()
const fonts = useFontStore()
const host = useTemplateRef<HTMLElement>('host')
let screen: EditorScreen | null = null
let isGone = false

function show(): void {
  screen?.show(props.buffer, props.label)
  // Reading a file takes time, and the user may be typing in the terminal by now.
  if (props.active && !isFieldInUse()) screen?.focus()
}

onMounted(async () => {
  const kit = await props.loadKit()
  if (isGone || !host.value) return
  screen = kit.openScreen(host.value, {
    isSaveKey: (pressed) => shortcuts.actionOf(pressed) === 'saveFile',
    onSave: () => emit('save'),
  })
  show()
})
watch(() => props.buffer, show)
watch(
  () => fonts.drawn,
  () => screen?.followFont(),
)
defineExpose({
  focus: () => screen?.focus(),
  goToLine: (line: number) => screen?.goToLine(line),
})
onBeforeUnmount(() => {
  isGone = true
  screen?.dispose()
})
</script>

<template>
  <div ref="host" class="text" />
</template>

<style scoped>
.text {
  flex: 1 1 0;
  min-height: 0;
}
</style>

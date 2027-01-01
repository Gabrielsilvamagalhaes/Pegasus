<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef, watch } from 'vue'
import { type SqlEditor, sqlEditorKey } from '../../services/database/sqlEditor'
import { injectRequired } from '../../services/injectRequired'
import { useFontStore } from '../../stores/fonts/useFontStore'

/** A text of SQL with colors. The user can write in it unless it is `readOnly`. */
const props = withDefaults(defineProps<{ label: string; readOnly?: boolean }>(), {
  readOnly: false,
})
const text = defineModel<string>({ required: true })
const emit = defineEmits<{ run: [text: string]; save: [] }>()

const load = injectRequired(sqlEditorKey)
const fonts = useFontStore()
const host = useTemplateRef<HTMLElement>('host')
let editor: SqlEditor | null = null
let isGone = false

const run = () => emit('run', editor?.chosenText() ?? text.value)
defineExpose({ run })

onMounted(async () => {
  const open = await load()
  if (isGone || !host.value) return
  editor = open(host.value, {
    text: text.value,
    label: props.label,
    isReadOnly: props.readOnly,
    onChanged: (typed) => {
      text.value = typed
    },
    onRun: run,
    onSave: () => emit('save'),
  })
  if (!props.readOnly) editor.focus()
})
watch(text, (shown) => {
  if (props.readOnly) editor?.show(shown)
})
watch(
  () => fonts.drawn,
  () => editor?.followFont(),
)
onBeforeUnmount(() => {
  isGone = true
  editor?.dispose()
})
</script>

<template>
  <div ref="host" class="sql" />
</template>

<style scoped>
.sql {
  min-height: 0;
  overflow: hidden;
}
</style>

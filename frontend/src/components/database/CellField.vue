<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'

/** The field in a cell. Enter keeps the text, Shift+Enter adds a line and Escape gives up. */
const props = defineProps<{ label: string; text: string }>()
const emit = defineEmits<{ keep: [text: string]; cancel: [] }>()

const field = useTemplateRef<HTMLTextAreaElement>('field')
const lines = Math.min(8, props.text.split('\n').length)
let isDone = false

/** Taking the field away blurs it, which must not count as one more answer. */
function finish(tell: () => void): void {
  if (isDone) return
  isDone = true
  tell()
}
const keep = () => finish(() => emit('keep', field.value?.value ?? props.text))
const cancel = () => finish(() => emit('cancel'))

onMounted(() => {
  field.value?.focus({ preventScroll: true })
  field.value?.select()
})
</script>

<template>
  <textarea
    ref="field"
    name="cell-value"
    spellcheck="false"
    :class="{ tall: lines > 1 }"
    :rows="lines"
    :aria-label="label"
    :value="text"
    @blur="keep"
    @click.stop
    @keydown.stop
    @keydown.enter.exact.prevent="keep"
    @keydown.esc.prevent="cancel"
  />
</template>

<style scoped>
textarea {
  position: absolute;
  z-index: 1;
  inset: 0 auto auto 0;
  width: 100%;
  min-height: 28px;
  height: 28px;
  padding: 4px 12px;
  border: 0;
  border-radius: 0;
  outline: 2px solid var(--you);
  outline-offset: -2px;
  background: var(--solid-surface, var(--surface));
  color: var(--text);
  font: inherit;
  text-align: inherit;
  text-decoration: none;
  white-space: pre;
  resize: none;
  overflow: hidden;
}

.tall {
  width: max(100%, 260px);
  height: auto;
  overflow: auto;
}
</style>

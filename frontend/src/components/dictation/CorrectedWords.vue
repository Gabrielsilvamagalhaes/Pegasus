<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'
import type { TextPart } from '../../composables/dictation/correctedText'

/**
 * Lies behind the field of the chat and lights up the words that were just corrected: a
 * field cannot mark a part of its own text.
 */
const props = defineProps<{
  parts: readonly TextPart[]
  field: HTMLTextAreaElement | null
}>()

const root = useTemplateRef<HTMLElement>('root')
onMounted(() => {
  if (root.value && props.field) root.value.scrollTop = props.field.scrollTop
})
</script>

<template>
  <div ref="root" class="behind" aria-hidden="true"><component
    :is="part.isChanged ? 'mark' : 'span'"
    v-for="(part, place) in parts"
    :key="place"
  >{{ part.text }}</component></div>
</template>

<style scoped>
/* The measures of the field in ChatComposer.vue: each word is right behind its own. */
.behind {
  position: absolute;
  inset: 0;
  padding: 10px 12px 4px;
  overflow: hidden;
  color: transparent;
  font: 400 13px / 1.5 var(--font-ui);
  white-space: pre-wrap;
  overflow-wrap: break-word;
  pointer-events: none;
}

mark {
  border-radius: 4px;
  background: transparent;
  color: inherit;
  animation: fade 0.9s ease-out;
}

@keyframes fade {
  from {
    background: color-mix(in srgb, var(--you) 35%, transparent);
  }
}

@media (prefers-reduced-motion: reduce) {
  mark {
    animation: none;
  }
}
</style>

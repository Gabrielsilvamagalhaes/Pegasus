<script setup lang="ts">
import { nextTick, onMounted, shallowRef, useTemplateRef, watch } from 'vue'
import { type FormedWord, formedWords } from '../../composables/dictation/formedWords'

/**
 * Looks like the field of the chat while the user speaks: what they typed, and behind it
 * what they said until now. New words form letter by letter.
 */
const props = defineProps<{
  typed: string
  spoken: string
  /** Stands there while nothing was said. */
  hint: string
}>()

const root = useTemplateRef<HTMLElement>('root')
const words = shallowRef<FormedWord[]>([])
const goToEnd = () => {
  if (root.value) root.value.scrollTop = root.value.scrollHeight
}
watch(
  () => props.spoken,
  async (spoken) => {
    words.value = formedWords(words.value, spoken)
    await nextTick()
    goToEnd()
  },
  { immediate: true },
)
onMounted(goToEnd)
</script>

<template>
  <p ref="root" class="forming">
    <span v-if="typed" class="typed">{{ `${typed} ` }}</span>
    <span v-if="!words.length" class="hint">{{ hint }}</span>
    <!-- A screen reader gets words, not letters. -->
    <span class="unseen">{{ spoken }}</span>
    <span
      v-for="(word, place) in words"
      :key="word.key"
      class="word"
      :class="{ guess: place === words.length - 1, corrected: word.isCorrected }"
      aria-hidden="true"
    ><span
      v-for="(letter, n) in word.letters"
      :key="n"
      class="letter"
      :style="{ animationDelay: `${letter.wait}ms` }"
    >{{ letter.text }}</span></span>
  </p>
</template>

<style scoped>
/* The measures of the field in ChatComposer.vue, so that nothing moves. */
.forming {
  position: relative;
  min-height: 56px;
  max-height: min(200px, 30vh);
  margin: 0;
  padding: 10px 12px 4px;
  overflow-y: auto;
  font: 400 13px / 1.5 var(--font-ui);
}

.typed {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.hint,
.guess {
  color: var(--text-muted);
}

.word {
  display: inline-block;
  max-width: 100%;
  margin-right: 0.28em;
  border-radius: 4px;
  overflow-wrap: anywhere;
  transition: color 0.4s;
}

.letter {
  display: inline-block;
  animation: form 0.38s cubic-bezier(0.2, 0.7, 0.3, 1) backwards;
}

.corrected {
  animation: fade 0.9s ease-out;
}

.corrected .letter {
  animation: none;
}

.unseen {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

@keyframes form {
  from {
    opacity: 0;
    filter: blur(4px);
    transform: translateY(5px);
  }
}

@keyframes fade {
  from {
    background: color-mix(in srgb, var(--you) 35%, transparent);
  }
}

@media (prefers-reduced-motion: reduce) {
  .word {
    transition: none;
  }

  .corrected,
  .letter {
    animation: none;
  }
}
</style>

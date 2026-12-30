<script setup lang="ts">
import { nextTick, shallowRef, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { type FormedWord, formedWords } from '../../composables/dictation/formedWords'

/** What the user said until now. New words form letter by letter. */
const props = defineProps<{
  text: string
  /** Whether the user is done: then the last word is no guess any more. */
  isWhole: boolean
}>()

const { t } = useI18n()
const root = useTemplateRef<HTMLElement>('root')
const words = shallowRef<FormedWord[]>([])
watch(
  () => props.text,
  async (text) => {
    words.value = formedWords(words.value, text)
    await nextTick()
    if (root.value) root.value.scrollTop = root.value.scrollHeight
  },
  { immediate: true },
)
</script>

<template>
  <p ref="root" class="spoken">
    <span v-if="!words.length" class="hint">{{ t('dictation.speakNow') }}</span>
    <!-- A screen reader gets words, not letters. -->
    <span class="unseen">{{ text }}</span>
    <span
      v-for="(word, place) in words"
      :key="word.key"
      class="word"
      :class="{ guess: !isWhole && place === words.length - 1 }"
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
/* Two lines at first, as the field. A long text scrolls and shows its end. */
.spoken {
  position: relative;
  min-height: 47px;
  max-height: min(152px, 30vh);
  margin: 0 0 -5px;
  /* Room for letters on their way up, which would otherwise make it scroll. */
  padding-bottom: 5px;
  overflow-y: auto;
  font-size: 14px;
  line-height: 1.5;
}

.hint,
.guess {
  color: var(--text-muted);
}

.word {
  display: inline-block;
  max-width: 100%;
  margin-right: 0.28em;
  overflow-wrap: anywhere;
  transition: color 0.4s;
}

.letter {
  display: inline-block;
  animation: form 0.38s cubic-bezier(0.2, 0.7, 0.3, 1) backwards;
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

@media (prefers-reduced-motion: reduce) {
  .word {
    transition: none;
  }

  .letter {
    animation: none;
  }
}
</style>

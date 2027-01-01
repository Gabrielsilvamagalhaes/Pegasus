<script setup lang="ts">
import type { IconName } from '../icons/iconShapes'
import WindowIcon from '../icons/WindowIcon.vue'

/** Something that happened between agents. With `opens` the whole card leads to one. */
defineProps<{
  icon: IconName
  title: string
  /** What a click does, or empty when there is nowhere to go. */
  opens: string
  text: string
}>()
/** `aside` stands at the end of the title, and the rest below the text. */
defineSlots<{ aside?(): unknown; default?(): unknown }>()
const emit = defineEmits<{ select: [] }>()
</script>

<template>
  <article>
    <h3>
      <WindowIcon :name="icon" :size="13" />
      <button
        v-if="opens"
        type="button"
        class="whole"
        name="open-letter-agent"
        :title="opens"
        @click="emit('select')"
      >
        {{ title }}
      </button>
      <template v-else>{{ title }}</template>
      <slot name="aside" />
    </h3>
    <p>{{ text }}</p>
    <slot />
  </article>
</template>

<style scoped>
article {
  position: relative;
  display: grid;
  gap: 3px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 9px;
}

article:has(.whole:hover) {
  border-color: var(--field-border);
}

h3 {
  display: flex;
  gap: 6px;
  align-items: center;
  margin: 0;
  color: var(--agent);
  font: 600 12px / 1.4 var(--font-ui);
}

.whole {
  min-height: 0;
  padding: 0;
  border: 0;
  color: inherit;
  font: inherit;
}

/* The whole card opens the agent. */
.whole::after {
  position: absolute;
  border-radius: 9px;
  content: "";
  inset: 0;
}

.whole:focus-visible {
  outline: none;
}

.whole:focus-visible::after {
  outline: 2px solid var(--you);
}

.whole:hover:not(:disabled) {
  background: transparent;
}

p {
  line-height: 1.5;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
</style>

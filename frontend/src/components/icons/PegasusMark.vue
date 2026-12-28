<script setup lang="ts">
import { computed } from 'vue'

/**
 * The wing of Pegasus with a prompt under it. `simple` leaves out the prompt and one
 * feather, for sizes where they would blur: it stands for the agent.
 */
const props = withDefaults(
  defineProps<{ size: number; simple?: boolean; label?: string }>(),
  { simple: false, label: '' },
)
const meaning = computed(() =>
  props.label ? { role: 'img', 'aria-label': props.label } : { 'aria-hidden': true },
)
</script>

<template>
  <svg v-bind="meaning" viewBox="0 0 64 64" :width="size" :height="size">
    <title v-if="label">{{ label }}</title>
    <template v-if="simple">
      <path d="M4 6C25 7 45 16 60 32L31 58H15L41 33.5C31 22 18 14 4 6Z" />
      <path d="M8 25C19 27.5 27 32 34 38L25 46C21.5 38 16 31 8 25Z" />
    </template>
    <template v-else>
      <path d="M2 5C21 6 38 14 51 28.5L25 52H11.5L35 30C25.5 19.5 14 12 2 5Z" />
      <path d="M5.5 18.5C15.5 21 24 25 31 31.5L25.5 36.5C20 29.5 13.5 23.5 5.5 18.5Z" />
      <path d="M9.5 31C14.5 32.5 18.5 34.5 22 38L16.5 43C15 38.5 12.5 34.5 9.5 31Z" />
      <path class="prompt" d="M36 50H61V58H36Z" />
    </template>
  </svg>
</template>

<style scoped>
svg {
  flex: none;
  fill: currentcolor;
}

.prompt {
  fill: var(--agent);
}
</style>

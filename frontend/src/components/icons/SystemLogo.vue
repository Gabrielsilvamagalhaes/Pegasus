<script setup lang="ts">
import { type SystemName, systemLogos } from './systemLogos'

/** The mark of a system in its color. Decoration: what it stands for is said beside it. */
withDefaults(defineProps<{ name: SystemName; size?: number }>(), { size: 16 })
</script>

<template>
  <svg aria-hidden="true" viewBox="0 0 24 24" :width="size" :height="size">
    <path :d="systemLogos[name].path" :style="{ '--logo': systemLogos[name].color }" />
  </svg>
</template>

<style scoped>
svg {
  flex: none;
}

/* The colors were chosen for a dark window. */
path {
  fill: light-dark(color-mix(in srgb, var(--logo) 65%, black), var(--logo));
}
</style>

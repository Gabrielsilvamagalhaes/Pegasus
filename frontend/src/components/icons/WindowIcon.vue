<script setup lang="ts">
import { computed } from 'vue'
import { type IconName, iconShapes } from './iconShapes'

/** Decoration beside a text, unless `label` says what it stands for. */
const props = withDefaults(defineProps<{ name: IconName; size?: number; label?: string }>(), {
  size: 16,
  label: '',
})
const meaning = computed(() =>
  props.label ? { role: 'img', 'aria-label': props.label } : { 'aria-hidden': true },
)
</script>

<template>
  <svg v-bind="meaning" viewBox="0 0 24 24" :width="size" :height="size">
    <title v-if="label">{{ label }}</title>
    <path :d="iconShapes[name]" />
  </svg>
</template>

<style scoped>
svg {
  flex: none;
  fill: none;
  stroke: currentcolor;
  stroke-width: 1.8;
  stroke-linecap: round;
  stroke-linejoin: round;
}
</style>

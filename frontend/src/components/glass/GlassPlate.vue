<script setup lang="ts">
import { inject, ref } from 'vue'
import { isGlassShownKey } from '../../services/glass/isGlassShown'

/**
 * The glass of what floats over text. Goes first in an element with `data-glass="over"`,
 * and is nothing in a theme without glass. services/glass/glassPlate.ts draws on it.
 */
const isGlass = inject(isGlassShownKey, () => ref(false), true)
</script>

<template>
  <template v-if="isGlass">
    <div class="glass-frost" aria-hidden="true" />
    <canvas class="glass-plate" aria-hidden="true" />
  </template>
</template>

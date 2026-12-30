<script setup lang="ts">
import { computed } from 'vue'
import type { VoiceAnimation } from '../../types/dictation/dictation'
import VoiceBars from './VoiceBars.vue'
import VoiceWave from './VoiceWave.vue'

/**
 * The chosen animation, as high as the voice is loud. `level` goes from 0 to 1. The drawing
 * reads it in `--voice`: scaled from here, its lines would get thin in silence and vanish.
 */
const props = defineProps<{ animation: VoiceAnimation; level: number }>()

const views = { wave: VoiceWave, bars: VoiceBars }
/** Nearly flat in silence, so that a microphone that hears nothing is noticed. */
const scale = computed(() => (0.12 + 0.88 * Math.min(1, Math.max(0, props.level))).toFixed(2))
</script>

<template>
  <div class="meter" aria-hidden="true" :data-animation="animation" :style="{ '--voice': scale }">
    <component :is="views[animation]" />
  </div>
</template>

<style scoped>
.meter {
  flex: 1;
  min-width: 0;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { isLightTheme, tonesOf } from '../../services/themes/themeTones'
import { type Theme, terminalColorNames } from '../../types/themes/theme'

/** A small window in the colors of a theme. Decoration: the name of the theme is beside it. */
const props = defineProps<{ theme: Theme }>()

const tones = computed(() => tonesOf(props.theme))
// Prompts and listings use the bright colors on dark ground, which is where they read.
const dots = computed(() => {
  const first = isLightTheme(props.theme) ? 1 : 9
  return terminalColorNames.slice(first, first + 6).map((name) => props.theme.terminal[name])
})
</script>

<template>
  <span class="miniature" :class="theme.material" aria-hidden="true" :style="tones">
    <span class="bars"><i class="selected" /><i /><i /><i /></span>
    <!-- A sample of what a terminal shows, so not a text of the interface. -->
    <span class="terminal">
      <span><span :style="{ color: dots[1] }">~</span>$ ls <span :style="{ color: dots[3] }">src</span></span>
      <span class="dots"><i v-for="(color, at) in dots" :key="at" :style="{ background: color }" /></span>
    </span>
  </span>
</template>

<style scoped>
.miniature {
  display: flex;
  gap: 6px;
  height: 68px;
  padding: 6px;
  border-radius: 7px;
  background: var(--surface-raised);
}

.bars {
  display: grid;
  flex: 0 0 26%;
  gap: 5px;
  align-content: start;
  padding: 4px 2px 0;
}

.bars i {
  width: 72%;
  height: 4px;
  border-radius: 2px;
  background: var(--text-muted);
}

.bars .selected {
  width: 100%;
  height: 11px;
  border-radius: 3px;
  background: var(--surface-selected);
}

.terminal {
  display: grid;
  flex: 1;
  align-content: space-between;
  min-width: 0;
  padding: 6px 7px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 5px;
  background: var(--surface);
  color: var(--text);
  font: 600 10px / 14px var(--font-terminal);
  white-space: nowrap;
}

.dots {
  display: flex;
  gap: 4px;
}

.dots i {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

/* Some of the wallpaper of styles/glass.css, which stays behind the panes. */
.glass {
  background:
    radial-gradient(60% 90% at 6% 110%, #19b7c9 50%, transparent 51%),
    radial-gradient(70% 90% at 95% 112%, #7a4be8 52%, transparent 53%),
    linear-gradient(160deg, #1f6fd0, #2c2a80);
}

.glass .terminal {
  border-color: rgb(255 255 255 / 45%);
  background: color-mix(in srgb, var(--surface) 82%, transparent);
}

.glass .bars .selected {
  background: rgb(255 255 255 / 40%);
}

.glass .bars i {
  background: rgb(255 255 255 / 70%);
}
</style>

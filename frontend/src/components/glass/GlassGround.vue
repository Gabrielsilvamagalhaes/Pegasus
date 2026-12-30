<script setup lang="ts">
import { inject, useTemplateRef } from 'vue'
import { useLiquidGlass } from '../../composables/glass/useLiquidGlass'
import { createGlassPainterKey } from '../../services/glass/glassPainter'
import { useThemeStore } from '../../stores/themes/useThemeStore'

/** The wallpaper under a window of glass, with its panes, and the panes that go. */
const store = useThemeStore()
const ground = useTemplateRef<HTMLCanvasElement>('ground')
const ghost = useTemplateRef<HTMLCanvasElement>('ghost')

useLiquidGlass({
  ground,
  ghost,
  theme: () => store.shown,
  // Without a graphics card the styles draw plainer glass.
  createPainter: inject(createGlassPainterKey, () => () => null, true),
  clock: {
    request: (callback) => window.requestAnimationFrame(callback),
    cancel: (id) => window.cancelAnimationFrame(id),
  },
  root: document.documentElement,
})
</script>

<template>
  <div aria-hidden="true">
    <canvas ref="ground" class="ground" />
    <canvas ref="ghost" class="ghost" hidden />
  </div>
</template>

<style scoped>
canvas {
  position: fixed;
  pointer-events: none;
}

.ground {
  z-index: -1;
  inset: 0;
  width: 100%;
  height: 100%;
}

/* Under the menus (60), so that the next one opens over it. */
.ghost {
  z-index: 59;
}

.ghost[hidden] {
  display: none;
}
</style>

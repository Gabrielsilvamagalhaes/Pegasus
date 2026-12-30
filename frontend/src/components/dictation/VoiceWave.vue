<script setup lang="ts">
import { useId } from 'vue'

/** Three lines that slide past each other. `--voice` of the parent is how high. */
const drawingId = useId()
const period = 120
const width = 480
const middle = 18

/** Whole periods, so that sliding by one of them loops without a jump. */
function sinePath(amplitude: number, phase: number): string {
  const points = Array.from({ length: width / 6 + 1 }, (_, index) => {
    const x = index * 6
    const y = middle + amplitude * Math.sin((2 * Math.PI * x) / period + phase)
    return `${x} ${y.toFixed(1)}`
  })
  return `M${points.join(' L')}`
}
const lines = [
  { name: 'back', path: sinePath(9, 2.2) },
  { name: 'between', path: sinePath(11, 1.1) },
  { name: 'front', path: sinePath(14, 0) },
]
</script>

<template>
  <div class="wave">
    <!-- Repeated to the side for a wide chat, where one drawing is too short. -->
    <svg
      v-for="line in lines"
      :key="line.name"
      aria-hidden="true"
      :class="line.name"
      width="100%"
      height="36"
    >
      <defs>
        <pattern :id="`${drawingId}-${line.name}`" width="480" height="36" patternUnits="userSpaceOnUse">
          <path :d="line.path" />
        </pattern>
      </defs>
      <rect width="100%" height="36" :fill="`url(#${drawingId}-${line.name})`" />
    </svg>
  </div>
</template>

<style scoped>
.wave {
  position: relative;
  height: 36px;
  overflow: hidden;
  mask-image: linear-gradient(90deg, transparent, #000 14%, #000 86%, transparent);
}

/* Wider than its place by the period that it slides. */
svg {
  position: absolute;
  inset: 0 auto 0 0;
  width: calc(100% + 120px);
  animation: slide 1.9s linear infinite;
}

path {
  fill: none;
  stroke: var(--you);
  stroke-width: 2.4;
  vector-effect: non-scaling-stroke;
  transform: scaleY(var(--voice));
  transform-origin: 0 18px;
  transition: transform 0.12s ease-out;
}

.between {
  animation-duration: 2.6s;
}

.between path {
  stroke: color-mix(in srgb, var(--you) 65%, var(--surface-raised));
  stroke-width: 1.8;
}

.back {
  animation-duration: 3.4s;
}

.back path {
  stroke: var(--border);
  stroke-width: 1.8;
}

@keyframes slide {
  to {
    transform: translateX(-120px);
  }
}

/* It stays still: the button beside it shows that Pegasus listens. */
@media (prefers-reduced-motion: reduce) {
  svg {
    animation: none;
  }

  path {
    transform: scaleY(0.6);
    transition: none;
  }
}
</style>

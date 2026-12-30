<script setup lang="ts">
/** Bars that go up and down one after the other. `--voice` of the parent is how high. */
const heights = [8, 14, 20, 11, 17, 24, 13, 9, 19, 26, 15, 10, 22, 16, 12, 25, 18, 9, 14, 21, 11, 17]
const bars = Array.from({ length: 44 }, (_, index) => ({
  '--height': `${heights[index % heights.length]}px`,
  animationDelay: `${(index * -0.13).toFixed(2)}s`,
}))
</script>

<template>
  <div class="bars">
    <span v-for="(bar, index) in bars" :key="index" :style="bar" />
  </div>
</template>

<style scoped>
.bars {
  display: flex;
  gap: 3px;
  align-items: center;
  justify-content: space-between;
  height: 36px;
  overflow: hidden;
}

span {
  flex: none;
  width: 3px;
  height: calc(var(--height) * var(--voice));
  min-height: 3px;
  border-radius: 2px;
  background: var(--you);
  transition: height 0.12s ease-out;
  animation: beat 0.9s ease-in-out infinite;
}

@keyframes beat {
  50% {
    transform: scaleY(calc(1 - 0.65 * var(--voice)));
  }
}

/* They stay still: the button beside them shows that Pegasus listens. */
@media (prefers-reduced-motion: reduce) {
  span {
    height: calc(var(--height) * 0.6);
    transition: none;
    animation: none;
  }
}
</style>

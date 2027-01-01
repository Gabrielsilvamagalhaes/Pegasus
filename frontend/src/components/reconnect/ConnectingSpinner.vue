<template>
  <!-- Decoration: the title beside it says the same. -->
  <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
    <path d="M12 3.500a8.500 8.500 0 1 1-8.500 8.500" />
  </svg>
</template>

<style scoped>
svg {
  flex: none;
  fill: none;
  stroke: var(--you);
  stroke-width: 2.2;
  stroke-linecap: round;
  animation: connecting 1s linear infinite;
}

@keyframes connecting {
  to {
    transform: rotate(360deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  svg {
    animation: none;
  }
}
</style>

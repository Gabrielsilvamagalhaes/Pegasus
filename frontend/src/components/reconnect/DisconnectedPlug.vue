<template>
  <!-- Decoration: the title under it says the same. -->
  <svg viewBox="0 0 160 56" width="160" height="56" aria-hidden="true">
    <g class="half left">
      <path d="M0 28h42M42 16h14a4 4 0 0 1 4 4v16a4 4 0 0 1-4 4H42zM60 22h10M60 34h10" />
    </g>
    <path class="spark" d="M80 10v7M80 39v7M73 14l3 4M87 14l-3 4M73 42l3-4M87 42l-3-4" />
    <g class="half right">
      <path d="M160 28h-42M118 14h-14a8 8 0 0 0-8 8v12a8 8 0 0 0 8 8h14z" />
    </g>
  </svg>
</template>

<style scoped>
svg {
  overflow: visible;
  fill: none;
  stroke: var(--text-muted);
  stroke-width: 2.4;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.spark {
  stroke: var(--danger);
  opacity: 0;
  animation: spark 500ms ease-out 350ms;
}

/* Plugged in at first, then pulled apart: it stays as the drawing has it. */
.left {
  animation: pulled-left 650ms cubic-bezier(0.3, 1.5, 0.6, 1) 300ms backwards;
}

.right {
  animation: pulled-right 650ms cubic-bezier(0.3, 1.5, 0.6, 1) 300ms backwards;
}

@keyframes pulled-left {
  from {
    transform: translateX(13px);
  }
}

@keyframes pulled-right {
  from {
    transform: translateX(-13px);
  }
}

@keyframes spark {
  30% {
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .half,
  .spark {
    animation: none;
  }
}
</style>

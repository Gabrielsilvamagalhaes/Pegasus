<script setup lang="ts">
/** Keys as caps. While they are only held, a place waits for the last one. */
defineProps<{ keys: readonly string[]; isComplete: boolean }>()
</script>

<template>
  <span class="keys" :class="{ complete: isComplete }">
    <template v-for="(key, index) in keys" :key="key">
      <span v-if="index > 0" class="plus" aria-hidden="true">+</span>
      <kbd>{{ key }}</kbd>
    </template>
    <template v-if="!isComplete">
      <span v-if="keys.length" class="plus" aria-hidden="true">+</span>
      <span class="waiting" aria-hidden="true">?</span>
    </template>
  </span>
</template>

<style scoped>
.keys {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  justify-content: center;
}

.plus {
  color: var(--text-muted);
  font-size: 16px;
}

kbd,
.waiting {
  display: inline-grid;
  place-items: center;
  min-width: 48px;
  height: 48px;
  padding: 0 14px;
  border: 1px solid var(--you);
  border-radius: 9px;
  font: 600 16px / 1 var(--font-ui);
}

kbd {
  background: var(--you);
  color: var(--text-on-color);
  animation: key-pop 0.16s ease-out;
}

.complete kbd {
  border-color: var(--key-line, var(--you));
  border-bottom-width: 4px;
  background: var(--surface-selected);
  color: var(--text);
}

.waiting {
  border-color: var(--border);
  border-style: dashed;
  color: var(--text-muted);
  animation: key-wait 1.4s ease-in-out infinite;
}

@keyframes key-pop {
  from {
    transform: translateY(-6px) scale(0.8);
    opacity: 0.3;
  }
}

@keyframes key-wait {
  50% {
    border-color: var(--text-muted);
  }
}

@media (prefers-reduced-motion: reduce) {
  kbd,
  .waiting {
    animation: none;
  }
}
</style>

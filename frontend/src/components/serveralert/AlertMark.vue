<script setup lang="ts">
import WindowIcon from '../icons/WindowIcon.vue'

/** How many alerts there are, on the button that leads to them. Its label says it in words. */
defineProps<{ count: number }>()
</script>

<template>
  <span class="mark" aria-hidden="true">
    <WindowIcon name="warning" :size="12" />
    <span class="number">{{ count }}</span>
  </span>
</template>

<style scoped>
.mark {
  display: flex;
  gap: 3px;
  align-items: center;
  padding: 0 6px 0 4px;
  border-radius: 9px;
  background: var(--danger);
  color: var(--text-on-color);
  font: 700 12px / 18px var(--font-ui);
}

/* The button has its icon alone: the count of requests is in the corner above. */
@media (max-width: 1000px) {
  .mark {
    position: absolute;
    right: -5px;
    bottom: -2px;
    padding: 2px;
  }

  .number {
    display: none;
  }
}
</style>

<script setup lang="ts">
import WindowIcon from '../icons/WindowIcon.vue'

/** Opens a page in the browser. `label` says which, for the ones who do not see it. */
defineProps<{ name: string; text: string; label: string }>()
</script>

<template>
  <button type="button" class="quiet" :name="name" :aria-label="label" :title="label">
    <span>{{ text }}</span>
    <WindowIcon name="openOut" :size="14" />
  </button>
</template>

<style scoped>
button {
  flex: 0 1 auto;
  gap: 5px;
  min-width: 0;
  max-width: 100%;
  min-height: 24px;
  padding: 0 5px;
  border-radius: 6px;
  color: var(--port-link, var(--you));
  font: 400 12px / 1.4 var(--font-terminal);
}

span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

button:hover span {
  text-decoration: underline;
  text-underline-offset: 2px;
}
</style>

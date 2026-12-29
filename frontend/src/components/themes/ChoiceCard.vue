<script setup lang="ts">
import WindowIcon from '../icons/WindowIcon.vue'

/** One of several looks to choose from, with a picture of it over its name. */
defineProps<{ title: string; isChosen: boolean }>()
defineSlots<{ default(): unknown; aside(): unknown; note(): unknown }>()
</script>

<template>
  <button type="button" :aria-pressed="isChosen">
    <slot />
    <span class="title">
      <span class="name">{{ title }}</span>
      <slot name="aside" />
      <WindowIcon v-if="isChosen" class="chosen" name="done" :size="16" />
    </span>
    <slot name="note" />
  </button>
</template>

<style scoped>
button {
  display: grid;
  gap: 7px;
  align-content: start;
  justify-content: stretch;
  min-width: 0;
  padding: 5px 5px 8px;
  border: 2px solid var(--border);
  border-radius: 11px;
  text-align: left;
}

button:hover {
  border-color: var(--field-border);
  background: transparent;
}

button[aria-pressed="true"] {
  border-color: var(--you);
}

.title {
  display: flex;
  gap: 6px;
  align-items: center;
  min-height: 18px;
  padding: 0 5px;
}

.name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chosen {
  color: var(--you);
}
</style>

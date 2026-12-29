<script setup lang="ts">
/** A state of the panel in words, with what the user can do about it under them. */
defineProps<{ title: string }>()
defineSlots<{ default(): unknown; way?(): unknown }>()
</script>

<template>
  <section class="note" role="status">
    <h3>{{ title }}</h3>
    <p><slot /></p>
    <slot name="way" />
  </section>
</template>

<style scoped>
.note {
  display: grid;
  gap: 10px;
  align-content: start;
  justify-items: start;
  padding: 16px 14px 18px;
  overflow-y: auto;
}

h3 {
  margin: 0;
  font: 600 15px / 1.35 var(--font-ui);
  overflow-wrap: anywhere;
}

p {
  color: var(--text-muted);
}
</style>

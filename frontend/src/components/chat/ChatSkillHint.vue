<script setup lang="ts">
/** What the chosen skill takes, where the user goes on writing in the field. */
defineProps<{ draft: string; hint: string }>()
</script>

<template>
  <p aria-hidden="true"><span>{{ draft }}</span>{{ hint }}</p>
</template>

<style scoped>
/* Its text stands as that of the field in ChatComposer does. */
p {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  padding: 10px 12px 4px;
  overflow: hidden;
  color: var(--text-muted);
  font: 400 13px / 1.5 var(--font-ui);
  pointer-events: none;
  white-space: pre;
}

span {
  visibility: hidden;
}
</style>

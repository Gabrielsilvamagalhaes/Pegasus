<script setup lang="ts">
/** The name over one pane of a split. Its marks, detail and buttons are slots. */
defineProps<{ name: string; focused: boolean }>()
defineSlots<{ mark?(): unknown; detail?(): unknown; default(): unknown }>()
</script>

<template>
  <header class="pane-heading" :class="{ focused }">
    <div class="name">
      <slot name="mark" />
      <strong>{{ name }}</strong>
      <slot name="detail" />
    </div>
    <slot />
  </header>
</template>

<style scoped>
.pane-heading {
  container-type: inline-size;
  display: flex;
  gap: 4px;
  align-items: center;
  height: var(--pane-heading);
  padding: 0 4px 0 12px;
  border-top: 2px solid transparent;
  background: color-mix(in srgb, var(--surface-raised) 60%, var(--surface));
  color: var(--text-muted);
}

/* The terminal that has the keyboard. */
.focused {
  border-top-color: var(--you);
  background: var(--surface-selected);
  color: var(--text);
}

.name {
  display: flex;
  flex: 1;
  gap: 8px;
  align-items: center;
  min-width: 0;
  height: 100%;
  user-select: none;
}

strong {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.name > :deep(.detail) {
  flex: 0 1000 auto;
  min-width: 0;
}

.name > :deep(.symbol svg) {
  width: 14px;
  height: 14px;
}

.pane-heading > :deep(button) {
  flex: none;
  width: 24px;
  min-height: 24px;
}

@container (max-width: 330px) {
  .name > :deep(.detail) {
    display: none;
  }
}
</style>

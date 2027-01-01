<script setup lang="ts">
import WindowIcon from '../icons/WindowIcon.vue'

/** Something about an AGENTS.md that the user has to decide, with the buttons for it. */
defineProps<{ title: string; text: string }>()
defineSlots<{ default(): unknown }>()
</script>

<template>
  <div class="warning" role="alert">
    <WindowIcon name="warning" :size="16" />
    <div class="words">
      <p><strong>{{ title }}</strong> {{ text }}</p>
      <div class="actions"><slot /></div>
    </div>
  </div>
</template>

<style scoped>
.warning {
  display: flex;
  flex: none;
  gap: 10px;
  padding: 11px 13px;
  border: 1px solid var(--agent);
  border-radius: 10px;
  background: var(--surface-approval);
}

.warning > :first-child {
  margin-top: 2px;
  color: var(--agent);
}

.words {
  display: grid;
  gap: 9px;
  min-width: 0;
}

strong {
  font-weight: 600;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>

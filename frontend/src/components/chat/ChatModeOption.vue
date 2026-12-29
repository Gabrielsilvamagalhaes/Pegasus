<script setup lang="ts">
import WindowIcon from '../icons/WindowIcon.vue'

/** One mode in the menu, with what it means or why it cannot be chosen. */
const props = defineProps<{ title: string; note: string; checked: boolean; unavailable: boolean }>()
const emit = defineEmits<{ pick: [] }>()

function onOptionClick(): void {
  if (!props.unavailable) emit('pick')
}
</script>

<template>
  <button
    type="button"
    class="quiet"
    role="menuitemradio"
    name="chat-mode-option"
    :aria-checked="checked"
    :aria-disabled="unavailable || undefined"
    @click="onOptionClick"
  >
    <span class="lines">
      <span>{{ title }}</span>
      <span class="note">{{ note }}</span>
    </span>
    <WindowIcon v-if="checked" name="done" :size="14" />
  </button>
</template>

<style scoped>
button {
  justify-content: space-between;
  padding: 5px 8px;
  font-weight: 400;
  text-align: left;
}

button[aria-disabled="true"] {
  background: transparent;
  color: var(--text-muted);
}

.lines {
  display: grid;
  min-width: 0;
}

.note {
  color: var(--text-muted);
  font-size: 12px;
}
</style>

<script setup lang="ts">
import WindowIcon from '../icons/WindowIcon.vue'

/** One mode or model in the menu, with what it means. */
withDefaults(
  defineProps<{ title: string; note: string; checked: boolean; name?: string }>(),
  { name: 'chat-mode-option' },
)
const emit = defineEmits<{ pick: [] }>()
</script>

<template>
  <button
    type="button"
    class="quiet"
    role="menuitemradio"
    :name="name"
    :aria-checked="checked"
    @click="emit('pick')"
  >
    <span class="lines">
      <span>{{ title }}</span>
      <span v-if="note" class="note">{{ note }}</span>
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

.lines {
  display: grid;
  min-width: 0;
}

.note {
  color: var(--text-muted);
  font-size: 12px;
}
</style>

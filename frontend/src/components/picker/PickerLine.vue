<script setup lang="ts">
import type { PickerOption } from '../../types/picker/pickerOption'
import ClaudeMark from '../icons/ClaudeMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'

defineProps<{ option: PickerOption; current: boolean }>()
</script>

<template>
  <!-- The focus stays in the field, which names the current option. -->
  <div role="option" tabindex="-1" :data-option="option.key" :aria-selected="current" :class="{ current }">
    <ClaudeMark v-if="option.icon === 'claude'" :size="16" />
    <WindowIcon v-else-if="option.icon" :name="option.icon" />
    <span class="title">{{ option.title }}</span>
    <span class="detail">{{ option.detail }}</span>
    <span v-for="note in option.notes" :key="note" class="note">{{ note }}</span>
  </div>
</template>

<style scoped>
div {
  display: flex;
  gap: 12px;
  align-items: center;
  min-height: 38px;
  padding: 0 14px;
  border-radius: var(--radius);
  cursor: default;
}

svg {
  color: var(--text-muted);
}

.current {
  background: var(--surface-selected);
}

.title,
.detail,
.note {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.title {
  flex: 0 1 auto;
  min-width: 108px;
  max-width: 45%;
  font-weight: 600;
}

.detail {
  flex: 1;
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
}

.note {
  flex: 0 1 auto;
  max-width: 30%;
  color: var(--text-muted);
}

@media (max-width: 560px) {
  .note {
    display: none;
  }
}
</style>

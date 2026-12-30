<script setup lang="ts" generic="Value extends DropdownValue">
import { computed, useId, useTemplateRef } from 'vue'
import { useDropdown } from '../../composables/dropdown/useDropdown'
import type { DropdownOption, DropdownValue } from '../../types/dropdown/dropdownOption'
import WindowIcon from '../icons/WindowIcon.vue'
import DropdownOptions from './DropdownOptions.vue'

/**
 * Shows the chosen option and opens a list of the others. It takes the place of
 * `<select>`, whose list WebKitGTK draws with the colors of the desktop, white over every
 * theme. It only asks for a change: what is shown is always `value`. Not for a modal
 * dialog, which makes the list inert.
 */
const props = defineProps<{
  name: string
  label: string
  value: Value
  options: readonly DropdownOption<Value>[]
  /** Shown while `value` is none of the options. */
  placeholder?: string
}>()
const emit = defineEmits<{ choose: [value: Value] }>()

const listId = useId()
const field = useTemplateRef<HTMLButtonElement>('field')
const chosen = computed(() => props.options.find(({ value }) => value === props.value))
const { isOpen, current, isPointed, toggle, close, pointAt, choose, onKeydown } = useDropdown(
  () => props.options,
  () => props.value,
  (value) => emit('choose', value),
)

function onFieldClick(): void {
  // Its blur closes the list, so it has to have the focus.
  field.value?.focus()
  toggle()
}
</script>

<template>
  <div class="dropdown">
    <button
      ref="field"
      type="button"
      role="combobox"
      :name="name"
      :aria-label="label"
      aria-haspopup="listbox"
      :aria-expanded="isOpen"
      :aria-controls="listId"
      :aria-activedescendant="isOpen && current >= 0 ? `${listId}-${current}` : undefined"
      @click="onFieldClick"
      @keydown="onKeydown"
      @blur="close"
    >
      <span :class="{ placeholder: !chosen }">{{ chosen?.text ?? placeholder }}</span>
      <WindowIcon name="chevronDown" :size="16" />
    </button>
    <Teleport v-if="isOpen && field" to="body">
      <DropdownOptions
        :id="listId"
        :anchor="field"
        :label="label"
        :options="options"
        :value="value"
        :current="current"
        :is-pointed="isPointed"
        @point="pointAt"
        @choose="choose"
        @lost="close"
      />
    </Teleport>
  </div>
</template>

<style scoped>
.dropdown {
  min-width: 0;
}

button {
  justify-content: space-between;
  width: 100%;
  min-width: 0;
  min-height: var(--dropdown-height, 36px);
  padding: 0 9px 0 11px;
  background: var(--surface);
  font-weight: 400;
  text-align: left;
}

button[aria-expanded="true"] {
  border-color: var(--you);
}

span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.placeholder,
svg {
  color: var(--text-muted);
}

svg {
  flex: none;
  transition: transform 0.2s ease-out;
}

button[aria-expanded="true"] svg {
  transform: rotate(180deg);
}

@media (prefers-reduced-motion: reduce) {
  svg {
    transition: none;
  }
}
</style>

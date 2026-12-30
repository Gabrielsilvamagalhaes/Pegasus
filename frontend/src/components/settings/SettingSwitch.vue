<script setup lang="ts">
/**
 * A box to tick that shows what is saved. A press only asks for a change: the box follows
 * once `checked` does, which it may never do.
 */
const props = defineProps<{
  name: string
  label: string
  note?: string
  checked: boolean
  disabled?: boolean
}>()
/** What stands behind the label, such as a badge. */
defineSlots<{ default?(): unknown }>()
const emit = defineEmits<{ change: [checked: boolean] }>()

function onBoxChange(event: Event): void {
  const box = event.target as HTMLInputElement
  const wanted = box.checked
  box.checked = props.checked
  emit('change', wanted)
}
</script>

<template>
  <label>
    <input type="checkbox" :name="name" :checked="checked" :disabled="disabled" @change="onBoxChange" />
    <span class="text">
      <span class="label">{{ label }}<slot /></span>
      <span v-if="note" class="note">{{ note }}</span>
    </span>
  </label>
</template>

<style scoped>
label {
  display: grid;
  grid-template-columns: 16px minmax(0, 1fr);
  gap: 10px;
  align-items: start;
}

input {
  margin-top: 1px;
}

.text {
  display: grid;
  gap: 2px;
}

.label {
  display: flex;
  flex-wrap: wrap;
  gap: 2px 8px;
  align-items: center;
}

.note {
  color: var(--text-muted);
}
</style>

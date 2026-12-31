<script setup lang="ts">
/** One key of ssh-agent that a host can use. */
defineProps<{
  label: string
  note: string
  fingerprint?: string
  checked: boolean
  /** The note is about something that is wrong. */
  warns?: boolean
}>()
const emit = defineEmits<{ choose: [] }>()
</script>

<template>
  <label :class="{ checked }">
    <input
      type="radio"
      name="held-key"
      :value="fingerprint ?? ''"
      :checked="checked"
      @change="emit('choose')"
    />
    <span class="what">
      <span class="name">{{ label }}</span>
      <span class="note" :class="{ warns }">
        {{ note }}
        <span v-if="fingerprint" class="fingerprint">{{ fingerprint }}</span>
      </span>
    </span>
  </label>
</template>

<style scoped>
label {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  padding: 7px 10px;
  border-radius: 7px;
  color: var(--text);
}

label:hover,
.checked {
  background: var(--surface-selected);
}

input {
  margin-top: 2px;
}

.what {
  display: grid;
  min-width: 0;
  overflow-wrap: anywhere;
}

.name {
  font-weight: 600;
}

.note {
  color: var(--text-muted);
  font-size: 12px;
}

.warns {
  color: var(--text);
}

.fingerprint {
  font-family: var(--font-terminal);
}
</style>

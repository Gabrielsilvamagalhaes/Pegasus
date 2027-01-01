<script setup lang="ts">
import { computed } from 'vue'

/** Something the agent ran, in one line that leads to where it is. */
const props = defineProps<{
  text: string
  /** How it ended, or empty. */
  note: string
  hasFailed: boolean
  canShow: boolean
}>()
const emit = defineEmits<{ show: [] }>()

const line = computed(() => props.text.replace(/\s+/g, ' '))
</script>

<template>
  <button type="button" class="run" :disabled="!canShow" :title="text" @click="emit('show')">
    <span class="mark"><slot /></span>
    <span class="line">{{ line }}</span>
    <span v-if="note" class="note" :class="{ failed: hasFailed }">{{ note }}</span>
  </button>
</template>

<style scoped>
.run {
  gap: 8px;
  justify-content: flex-start;
  width: 100%;
  min-height: 28px;
  padding: 0 8px;
  border: 0;
  border-radius: 7px;
  background: var(--surface-raised);
  font-weight: 400;
}

/* What is closed leads nowhere, but what ran there is still to be read. */
.run:disabled {
  opacity: 1;
}

.mark {
  display: flex;
  flex: none;
  color: var(--agent);
}

.line {
  flex: 1;
  overflow: hidden;
  font: 400 12px / 1.4 var(--font-terminal);
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.note {
  flex: none;
  color: var(--text-muted);
  font-size: 12px;
}

.failed {
  color: var(--danger);
}
</style>

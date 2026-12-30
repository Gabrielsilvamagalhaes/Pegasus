<script setup lang="ts">
import { computed } from 'vue'
import { useDatabaseFailureText } from '../../composables/database/useDatabaseFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { DatabaseConnection } from '../../types/database/connection'

/** Says what went wrong. What the user can do about it goes in the slot. */
const props = defineProps<{
  failure: CallFailure
  connection: DatabaseConnection | null
  /** It is about changes, of which none was kept. */
  isApplying?: boolean
}>()
defineSlots<{ default?(): unknown }>()

const explain = useDatabaseFailureText()
const said = computed(() => explain(props.failure, props.connection, props.isApplying))
</script>

<template>
  <div class="failed" role="alert">
    <h2>{{ said.title }}</h2>
    <p>{{ said.text }}</p>
    <p v-if="said.code" class="code">{{ said.code }}</p>
    <div v-if="$slots.default" class="actions"><slot /></div>
  </div>
</template>

<style scoped>
.failed {
  display: grid;
  gap: 6px;
  justify-items: start;
  padding: 16px 14px;
}

h2 {
  color: var(--danger);
  font-size: 14px;
}

p {
  max-width: 68ch;
  white-space: pre-line;
}

.code {
  color: var(--text-muted);
  font: 12px / 1.5 var(--font-terminal);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 6px;
}
</style>

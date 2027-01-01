<script setup lang="ts">
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import WindowIcon from '../icons/WindowIcon.vue'

/** What a panel did not do, which is the title, and why in the words of the server. */
defineProps<{ name: string; title: string; dismissLabel: string; failure: CallFailure }>()
const emit = defineEmits<{ dismiss: [] }>()

const textOf = useFailureText()
</script>

<template>
  <div class="failed" role="alert">
    <span>
      <strong>{{ title }}</strong>
      {{ textOf(failure) }}
    </span>
    <button
      type="button"
      class="icon"
      :name="`dismiss-${name}-failure`"
      :aria-label="dismissLabel"
      :title="dismissLabel"
      @click="emit('dismiss')"
    >
      <WindowIcon name="close" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.failed {
  display: flex;
  gap: 8px;
  align-items: start;
  padding: 10px 6px 10px 12px;
  border-radius: 8px;
  background: var(--surface-failure);
}

span {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

strong {
  color: var(--danger);
  font-weight: 600;
}

button {
  width: 24px;
  min-height: 24px;
}
</style>

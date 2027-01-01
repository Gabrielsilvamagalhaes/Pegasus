<script setup lang="ts">
import { useChatOutcomeStore } from '../../stores/chatoutcome/useChatOutcomeStore'
import WindowIcon from '../icons/WindowIcon.vue'

/**
 * On what leads to the chat, while an answer waits there. What it is on says it in words.
 */
const store = useChatOutcomeStore()
</script>

<template>
  <span v-if="store.unread.size" class="outcome" :class="{ failed: store.hasFailed }" aria-hidden="true">
    <WindowIcon :name="store.hasFailed ? 'warning' : 'done'" :size="12" />
  </span>
</template>

<style scoped>
.outcome {
  display: grid;
  flex: none;
  place-items: center;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: var(--success);
  color: var(--text-on-color);
}

.failed {
  background: var(--danger);
}
</style>

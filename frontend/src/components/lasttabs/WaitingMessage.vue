<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabName } from '../../composables/tabs/useTabName'
import { useFailureText } from '../../composables/useFailureText'
import { useReconnectStore } from '../../stores/reconnect/useReconnectStore'
import type { WaitingState } from '../../types/lasttabs/waitingState'
import type { SessionTab } from '../../types/tabs/tab'

/** What goes on with the connection of a waiting tab, and what the user can do. */
const props = defineProps<{ tab: SessionTab; state: Exclude<WaitingState, 'password'> }>()
const emit = defineEmits<{ connect: []; cancel: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const nameOf = useTabName()
const reconnects = useReconnectStore()
const title = computed(() => t(`lasttabs.pane.${props.state}`, { name: nameOf(props.tab) }))
const failureText = computed(() => {
  const failure = reconnects.attempts.get(props.tab.tabId)?.failure
  return failure ? textOf(failure) : ''
})
</script>

<template>
  <div class="message">
    <span v-if="state === 'connecting'" class="spinner" aria-hidden="true" />
    <h2 :role="state === 'failed' ? 'alert' : 'status'">{{ title }}</h2>
    <p v-if="failureText" class="failure">{{ failureText }}</p>
    <p v-else-if="tab.waiting?.directory" class="directory">{{ tab.waiting.directory }}</p>
    <button
      v-if="state === 'connecting'"
      type="button"
      name="cancel-waiting-tab"
      @click="emit('cancel')"
    >
      {{ t('lasttabs.pane.cancel') }}
    </button>
    <button v-else type="button" class="primary" name="connect-waiting-tab" @click="emit('connect')">
      {{ t(state === 'failed' ? 'lasttabs.pane.again' : 'lasttabs.pane.connect') }}
    </button>
  </div>
</template>

<style scoped>
.message {
  display: grid;
  gap: 10px;
  justify-items: center;
  width: min(340px, 100%);
  margin: auto;
  text-align: center;
  overflow-wrap: anywhere;
}

h2 {
  font-size: 14px;
}

p {
  margin: 0;
}

.failure {
  color: var(--danger);
}

.directory {
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
}

.spinner {
  width: 20px;
  height: 20px;
  border: 2px solid var(--you);
  border-right-color: transparent;
  border-radius: 50%;
  animation: turn 1s linear infinite;
}

@keyframes turn {
  to {
    transform: rotate(1turn);
  }
}

@media (prefers-reduced-motion: reduce) {
  .spinner {
    animation-duration: 4s;
  }
}
</style>

<script setup lang="ts">
import { useAlertText } from '../../composables/serveralert/useAlertText'
import type { ServerAlert } from '../../types/serveralert/serverAlert'
import WindowIcon from '../icons/WindowIcon.vue'

/** What is above its limit on a server, over its numbers. */
defineProps<{ alerts: readonly ServerAlert[] }>()

const { what, more } = useAlertText()
</script>

<template>
  <!-- There before the first alert, so that a screen reader hears of it. -->
  <div class="strips" :class="{ empty: !alerts.length }" role="status">
    <div v-for="alert in alerts" :key="`${alert.metric} ${alert.mountedOn}`" class="strip">
      <WindowIcon class="sign" name="warning" :size="17" />
      <p><strong>{{ what(alert) }}</strong> {{ more(alert) }}</p>
    </div>
  </div>
</template>

<style scoped>
.strips {
  display: grid;
  gap: 8px;
}

/* Takes no row, nor the space around one. */
.empty {
  position: absolute;
}

.strip {
  display: flex;
  gap: 10px;
  align-items: start;
  padding: 10px 14px;
  border: 1px solid var(--danger);
  border-radius: 10px;
  background: var(--surface-failure);
}

p {
  min-width: 0;
}

.sign {
  flex: none;
  margin-top: 1px;
  color: var(--danger);
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { SessionTab } from '../../types/tabs/tab'
import LostConnectionReason from './LostConnectionReason.vue'
import ReconnectSavedHost from './ReconnectSavedHost.vue'
import ReconnectTyped from './ReconnectTyped.vue'

defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
</script>

<template>
  <div v-if="tab.endReason" class="reconnect">
    <LostConnectionReason v-if="tab.endReason === 'connection_lost'" :session-id="tab.sessionId" />
    <p v-else>{{ t(`reconnect.reason.${tab.endReason}`) }}</p>
    <p class="hint">{{ t('reconnect.overlay.hint') }}</p>
    <!-- A saved host has a way to its credential. A typed password was not kept. -->
    <ReconnectSavedHost v-if="tab.hostId" :tab="tab" />
    <ReconnectTyped v-else :tab="tab" />
  </div>
</template>

<!-- Not scoped: both ways to reconnect share it, and it fits the dialog in. -->
<style>
/* In a corner: the last output of the session stays readable. */
.reconnect {
  position: absolute;
  top: 8px;
  right: 16px;
  display: grid;
  gap: 8px;
  width: min(340px, 100% - 32px);
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-raised);
  overflow-wrap: anywhere;
}

.reconnect p {
  margin: 0;
}

.reconnect .hint {
  color: var(--text-muted);
}

.reconnect .failure {
  color: var(--danger);
}

/* SecretPrompt is laid out for the whole workspace: here it fills the card. */
.reconnect form[role='dialog'] {
  width: auto;
  padding-top: 0;
}

.reconnect button[name='reconnect'] {
  justify-self: start;
  padding: 7px 14px;
  border: 0;
  border-radius: 6px;
  background: var(--accent);
  color: var(--accent-text);
  font-weight: 600;
}

.reconnect button[name='reconnect']:disabled {
  opacity: 0.6;
}
</style>

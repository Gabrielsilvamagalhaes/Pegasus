<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import DisconnectedPlug from './DisconnectedPlug.vue'
import LostConnectionReason from './LostConnectionReason.vue'
import ReconnectSavedHost from './ReconnectSavedHost.vue'
import ReconnectTyped from './ReconnectTyped.vue'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const losses = useLostTabStore()
/** The strip under the terminal tells what goes on, and leaves the output in sight. */
const isCaredFor = computed(() => losses.shownOf(props.tab.tabId) !== null)
/** The user reads the output: the card waits in a corner, with nothing over the rest. */
const isAside = ref(false)
watch(
  () => props.tab.endReason,
  () => {
    isAside.value = false
  },
)
</script>

<template>
  <!-- A new connection would open the login shell, which is not what this tab had. -->
  <div v-if="tab.endReason && !tab.program && !isCaredFor" class="disconnected" :class="{ aside: isAside }">
    <div class="reconnect">
      <DisconnectedPlug v-if="!isAside" />
      <h2>{{ t('reconnect.overlay.title') }}</h2>
      <LostConnectionReason v-if="tab.endReason === 'connection_lost'" :session-id="tab.sessionId" />
      <p v-else>{{ t(`reconnect.reason.${tab.endReason}`) }}</p>
      <p class="hint">{{ t('reconnect.overlay.hint') }}</p>
      <!-- A saved host has a way to its credential. A typed password was not kept. -->
      <ReconnectSavedHost v-if="tab.hostId" :tab="tab" />
      <ReconnectTyped v-else :tab="tab" />
      <button v-if="!isAside" type="button" class="quiet" name="read-output" @click="isAside = true">
        {{ t('reconnect.overlay.readOutput') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
/* Over the terminal, whose last output still shows through. */
.disconnected {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  overflow: auto;
  background: rgb(18 22 31 / 82%);
  animation: cover-terminal 350ms ease-out;
}

/* In a corner: the last output of the session stays readable, and can be scrolled. */
.aside {
  place-items: start end;
  padding: 8px 16px;
  background: transparent;
  animation: none;
  pointer-events: none;
}

.aside > .reconnect {
  justify-items: start;
  text-align: left;
  animation: none;
  pointer-events: auto;
}

@keyframes cover-terminal {
  from {
    opacity: 0;
  }
}

@keyframes card-rises {
  from {
    opacity: 0;
    transform: translateY(12px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .disconnected,
  .reconnect {
    animation: none;
  }
}
</style>

<!-- Not scoped: both ways to reconnect share it, and it fits the dialog in. -->
<style>
.reconnect {
  display: grid;
  gap: 8px;
  justify-items: center;
  width: min(340px, 100% - 32px);
  padding: 16px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-raised);
  text-align: center;
  overflow-wrap: anywhere;
  animation: card-rises 350ms ease-out;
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
  justify-self: stretch;
  width: auto;
  margin: 0;
  padding-top: 0;
  text-align: left;
}

.reconnect button[name='reconnect'] {
  justify-self: inherit;
  padding: 7px 14px;
  border: 0;
  border-radius: 6px;
  background: var(--you);
  color: var(--text-on-color);
  font-weight: 600;
}

.reconnect button[name='reconnect']:disabled {
  opacity: 0.6;
}
</style>

<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { autoReconnectKey } from '../../composables/reconnect/useAutoReconnect'
import { useFailureText } from '../../composables/useFailureText'
import { isOver, useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import WindowIcon from '../icons/WindowIcon.vue'
import ConnectingSpinner from './ConnectingSpinner.vue'
import LostPasswordForm from './LostPasswordForm.vue'

/**
 * What becomes of a lost connection, under the terminal, so that its last output can be
 * read. Without one it draws nothing.
 */
const props = defineProps<{ tab: SessionTab }>()

const { t, te } = useI18n()
const textOf = useFailureText()
// Optional: without it no tab is ever cared for, and nothing is shown.
const reconnect = inject(autoReconnectKey, null)
const store = useLostTabStore()
const shown = computed(() => store.shownOf(props.tab.tabId))
const host = computed(() => props.tab.label || props.tab.address)
const isStopped = computed(() => isOver(shown.value))
const text = computed(() => {
  const failure = store.lost[props.tab.tabId]?.failure
  if (shown.value === 'refused' && failure && failure.code !== 'terminal.auth_rejected') {
    return t('reconnect.strip.refused.because', { reason: textOf(failure) })
  }
  const key = `reconnect.strip.${shown.value}.text`
  return te(key) ? t(key, { seconds: store.secondsLeft(props.tab.tabId) }) : ''
})
</script>

<template>
  <LostPasswordForm
    v-if="reconnect && shown === 'password'"
    :tab="tab"
    @send="(secret) => reconnect?.sendSecret(tab.tabId, secret)"
    @dismiss="reconnect.stop(tab.tabId)"
  />
  <section
    v-else-if="reconnect && shown"
    class="strip"
    :aria-label="t('reconnect.strip.name', { host })"
  >
    <div class="news" :class="{ over: isStopped }">
      <ConnectingSpinner v-if="shown === 'connecting'" />
      <WindowIcon v-else class="mark" name="disconnected" :size="18" />
      <!-- Only this is read out: the seconds below change all the time. -->
      <strong role="status">{{ t(`reconnect.strip.${shown}.title`, { host }) }}</strong>
      <span v-if="text" class="text">{{ text }}</span>
    </div>
    <div class="actions">
      <button
        v-if="isStopped"
        type="button"
        class="small primary"
        name="reconnect-now"
        @click="reconnect.reconnect(tab.tabId)"
      >
        {{ t('reconnect.strip.reconnect') }}
      </button>
      <template v-else>
        <button type="button" class="small" name="stop-trying" @click="reconnect.stop(tab.tabId)">
          {{ t('reconnect.strip.stop') }}
        </button>
        <button
          v-if="shown !== 'connecting'"
          type="button"
          class="small"
          name="try-now"
          @click="reconnect.tryNow(tab.tabId)"
        >
          {{ t('reconnect.strip.tryNow') }}
        </button>
      </template>
    </div>
  </section>
</template>

<style scoped>
.strip {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 10px 14px;
  align-items: center;
  padding: 10px 14px;
  border-top: 1px solid var(--border);
  background: var(--surface-raised);
}

.news {
  display: grid;
  flex: 1 1 240px;
  grid-template-columns: 18px minmax(0, 1fr);
  gap: 2px 10px;
  align-items: center;
  min-width: 0;
}

.mark {
  color: var(--text-muted);
}

.over > .mark {
  color: var(--danger);
}

strong {
  font: 600 14px / 1.45 var(--font-ui);
  overflow-wrap: anywhere;
}

.text {
  grid-column: 2;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>

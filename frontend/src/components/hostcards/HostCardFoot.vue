<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostTabs } from '../../composables/hostcards/useHostTabs'
import { useLastConnectionText } from '../../composables/hostcards/useLastConnectionText'
import { useFailureText } from '../../composables/useFailureText'
import { useLastConnectionStore } from '../../stores/hostcards/useLastConnectionStore'
import { useHostAttemptStore } from '../../stores/hosts/useHostAttemptStore'
import type { HostId } from '../../types/hosts/host'
import AllowedHostMark from '../agentaccess/AllowedHostMark.vue'

/** How the connection to the host goes, whether it is open, or when it last was. */
const props = defineProps<{ hostId: HostId; agentAllowed: boolean; now: number }>()
const emit = defineEmits<{ connect: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const ageOf = useLastConnectionText()
const attempts = useHostAttemptStore()
const connections = useLastConnectionStore()
const { tabs, showLast } = useHostTabs(() => props.hostId)

const failure = computed(() => attempts.failureOf(props.hostId))
const last = computed(() => {
  const at = connections.lastOf(props.hostId)
  if (at === null) return null
  const moment = new Date(at)
  const exact = moment.toLocaleString(undefined, { dateStyle: 'long', timeStyle: 'short' })
  return { iso: moment.toISOString(), exact, text: ageOf(at, props.now) }
})
</script>

<template>
  <div class="foot">
    <template v-if="attempts.isConnecting(hostId)">
      <span class="spinner" />
      <span class="state" role="status">{{ t('hostcards.connecting') }}</span>
      <button type="button" class="small" name="cancel-card" @click="attempts.cancel(hostId)">
        {{ t('hostcards.cancel') }}
      </button>
    </template>
    <template v-else-if="failure">
      <span class="state failure" role="alert">{{ textOf(failure) }}</span>
      <button type="button" class="small" name="retry-card" @click="emit('connect')">
        {{ t('hostcards.retry') }}
      </button>
    </template>
    <template v-else-if="tabs.length">
      <span class="dot" />
      <span class="state">{{ t('hostcards.open', tabs.length) }}</span>
      <button type="button" class="small" name="show-card-tab" @click="showLast">
        {{ t('hostcards.showTab') }}
      </button>
    </template>
    <template v-else>
      <!-- Over the button of the card, for its title, so it connects by itself. -->
      <!-- biome-ignore lint/a11y/useKeyWithClickEvents: the button of the card has the keys -->
      <time v-if="last" :datetime="last.iso" :title="last.exact" @click="emit('connect')">
        {{ last.text }}
      </time>
      <span v-else class="never">{{ t('hostcards.never') }}</span>
      <AllowedHostMark v-if="agentAllowed" class="mark" />
    </template>
  </div>
</template>

<style scoped>
.foot {
  position: relative;
  display: flex;
  gap: 8px;
  align-items: center;
  min-height: 28px;
  pointer-events: none;
}

button,
time,
.mark {
  pointer-events: auto;
}

time,
.never {
  overflow: hidden;
  color: var(--text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.state {
  flex: 1;
  min-width: 0;
}

.mark {
  margin-left: auto;
}

.dot {
  flex: none;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--success);
}

.spinner {
  flex: none;
  width: 14px;
  height: 14px;
  border: 2px solid var(--border);
  border-top-color: var(--you);
  border-radius: 50%;
  animation: turn 0.9s linear infinite;
}

@keyframes turn {
  to {
    transform: rotate(360deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .spinner {
    animation: none;
  }
}
</style>

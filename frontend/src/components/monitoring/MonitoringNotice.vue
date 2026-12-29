<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import type { ServerPlace } from '../../types/tabs/viewTab'

/** Why the numbers do not go on, if they do not. */
const props = defineProps<{
  server: ServerPlace
  isConnected: boolean
  /** When the last numbers came, or 0. */
  readAt: number
  failure: CallFailure | null
  endedTab: SessionTab | null
}>()

const { t } = useI18n()
const textOf = useFailureText()
const tabs = useTabStore()
const stoppedText = computed(() =>
  props.readAt
    ? t('monitoring.ended.stopped', { time: new Date(props.readAt).toLocaleTimeString() })
    : t('monitoring.ended.never'),
)
</script>

<template>
  <section v-if="!isConnected" class="notice" role="status">
    <h2>{{ t('monitoring.ended.title', { name: server.name }) }}</h2>
    <p>{{ stoppedText }}</p>
    <button
      v-if="endedTab"
      type="button"
      name="show-ended-tab"
      @click="tabs.activate(endedTab.tabId)"
    >
      {{ t('monitoring.ended.show') }}
    </button>
  </section>
  <section v-else-if="failure" class="notice" role="status">
    <h2>{{ t('monitoring.failed') }}</h2>
    <p>{{ textOf(failure) }}</p>
  </section>
</template>

<style scoped>
.notice {
  display: grid;
  gap: 10px;
  justify-items: start;
  padding: 16px 18px;
  border: 1px solid var(--border);
  border-radius: 10px;
}

p {
  color: var(--text-muted);
}
</style>

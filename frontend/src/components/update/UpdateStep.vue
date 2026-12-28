<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { downloadedPercent, megabytes } from '../../composables/update/updateProgress'
import type { UpdateState } from '../../types/update/update'

const props = defineProps<{ state: UpdateState }>()
const emit = defineEmits<{ check: []; install: []; cancel: []; restart: [] }>()

const { t } = useI18n()

const isWaiting = computed(() => props.state.phase === 'idle' || props.state.phase === 'checking')
const checkText = computed(() => {
  if (props.state.phase === 'checking') return t('update.step.checking')
  if (props.state.available) return ''
  return t(props.state.checked ? 'update.step.latest' : 'update.step.unknown')
})
const offerText = computed(() => {
  if (props.state.manualCommand) return t('update.step.manual')
  return t('update.step.offer', { size: megabytes(props.state.sizeBytes) })
})
const progressText = computed(() => {
  const { receivedBytes, sizeBytes } = props.state
  return t('update.step.downloading', {
    received: megabytes(receivedBytes),
    size: megabytes(sizeBytes),
  })
})
</script>

<template>
  <section class="step">
    <!-- Keys keep the buttons apart: a focused one never turns into another. -->
    <template v-if="isWaiting">
      <p v-if="checkText" role="status">{{ checkText }}</p>
      <template v-if="state.available">
        <p>{{ offerText }}</p>
        <code v-if="state.manualCommand">{{ state.manualCommand }}</code>
      </template>
      <div class="actions">
        <button
          v-if="state.available && !state.manualCommand"
          key="install"
          type="button"
          name="install-update"
          class="primary"
          :disabled="state.phase === 'checking'"
          @click="emit('install')"
        >
          {{ t('update.step.install') }}
        </button>
        <button key="check" type="button" name="check-update" :disabled="state.phase === 'checking'" @click="emit('check')">
          {{ t('update.step.check') }}
        </button>
      </div>
    </template>
    <template v-else-if="state.phase === 'downloading'">
      <progress :value="downloadedPercent(state)" max="100" :aria-label="t('update.step.progress')" />
      <p>{{ progressText }}</p>
      <div class="actions">
        <button key="cancel" type="button" name="cancel-update" @click="emit('cancel')">
          {{ t('update.step.cancel') }}
        </button>
      </div>
    </template>
    <p v-else-if="state.phase === 'installing'" role="status">{{ t('update.step.installing') }}</p>
    <template v-else>
      <p role="status">{{ t('update.step.installed', { ...state }) }}</p>
      <p data-field="sessions">{{ t('update.step.restartSessions', state.activeSessions) }}</p>
      <div class="actions">
        <button key="restart" type="button" name="restart-pegasus" class="primary" @click="emit('restart')">
          {{ t('update.step.restart') }}
        </button>
      </div>
    </template>
  </section>
</template>

<style scoped>
.step {
  display: grid;
  gap: 12px;
}

p {
  margin: 0;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

progress {
  width: 100%;
  accent-color: var(--you);
}

code {
  padding: 9px 12px;
  border-radius: var(--radius);
  background: var(--surface);
  font: 400 12px / 1.5 var(--font-terminal);
  overflow-wrap: anywhere;
  user-select: all;
}
</style>

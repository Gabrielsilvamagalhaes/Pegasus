<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { releaseAddress, releasesAddress } from '../../composables/update/releasePages'
import { downloadedPercent, megabytes } from '../../composables/update/updateProgress'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import { linkOpenerKey } from '../../services/window/linkOpener'
import type { UpdateState } from '../../types/update/update'
import WindowIcon from '../icons/WindowIcon.vue'

/** The next step of an update, with the button for it. */
const props = defineProps<{ state: UpdateState }>()
const emit = defineEmits<{ install: []; cancel: []; restart: []; close: [] }>()

const { t } = useI18n()
const links = inject(linkOpenerKey, null)
const clipboard = inject(terminalClipboardKey, null)

const isWaiting = computed(() => props.state.phase === 'idle' || props.state.phase === 'checking')
const isOffered = computed(() => isWaiting.value && props.state.available !== '')
/** What GitHub says of the offered version when Pegasus knows nothing, or of them all. */
const page = computed(() => {
  const { available, news } = props.state
  if (!available) return { text: t('update.dialog.github'), address: releasesAddress }
  if (news.length) return null
  const text = t('update.dialog.githubVersion', { version: available })
  return { text, address: releaseAddress(available) }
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
    <button v-if="page" type="button" class="quiet page" name="open-release-page" @click="links?.open(page.address)">
      {{ page.text }}
      <WindowIcon name="link" :size="14" />
    </button>
    <progress
      v-if="state.phase === 'downloading'"
      :value="downloadedPercent(state)"
      max="100"
      :aria-label="t('update.step.progress')"
    />
    <div class="text">
      <p v-if="isOffered">{{ offerText }}</p>
      <p v-else-if="state.phase === 'downloading'">{{ progressText }}</p>
      <p v-else-if="state.phase === 'installing'" role="status">{{ t('update.step.installing') }}</p>
      <template v-else-if="state.phase === 'installed'">
        <p role="status">{{ t('update.step.installed', { ...state }) }}</p>
        <p data-field="sessions">{{ t('update.step.restartSessions', state.activeSessions) }}</p>
      </template>
    </div>
    <code v-if="isOffered && state.manualCommand">{{ state.manualCommand }}</code>
    <div class="actions">
      <!-- Keys keep the buttons apart: a focused one never turns into another. -->
      <button key="close" type="button" name="close-update" @click="emit('close')">
        {{ t('update.dialog.close') }}
      </button>
      <button
        v-if="isOffered && state.manualCommand && clipboard"
        key="copy"
        type="button"
        name="copy-update-command"
        class="primary"
        @click="clipboard.write(state.manualCommand)"
      >
        {{ t('update.step.copy') }}
      </button>
      <button
        v-if="isOffered && !state.manualCommand"
        key="install"
        type="button"
        name="install-update"
        class="primary"
        :disabled="state.phase === 'checking'"
        @click="emit('install')"
      >
        {{ t('update.step.install') }}
      </button>
      <button v-if="state.phase === 'downloading'" key="cancel" type="button" name="cancel-update" @click="emit('cancel')">
        {{ t('update.step.cancel') }}
      </button>
      <button
        v-if="state.phase === 'installed'"
        key="restart"
        type="button"
        name="restart-pegasus"
        class="primary"
        @click="emit('restart')"
      >
        {{ t('update.step.restart') }}
      </button>
    </div>
  </section>
</template>

<style scoped>
.step {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
}

.text {
  flex: 1 1 220px;
  min-width: 0;
  color: var(--text-muted);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-left: auto;
}

progress,
code {
  flex: 1 0 100%;
  width: 100%;
}

progress {
  accent-color: var(--you);
}

.page {
  padding: 0 8px;
  margin-left: -8px;
  color: var(--you);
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

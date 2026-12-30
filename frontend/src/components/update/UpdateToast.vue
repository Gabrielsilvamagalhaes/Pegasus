<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { downloadedPercent, megabytes } from '../../composables/update/updateProgress'
import type { UpdateToastKind } from '../../composables/update/updateToast'
import type { UpdateState } from '../../types/update/update'
import GlassPlate from '../glass/GlassPlate.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** Tells of an update in a corner of the window. It never takes the focus. */
const props = defineProps<{
  /** Null shows nothing. */
  kind: UpdateToastKind | null
  state: UpdateState
  failure: string
}>()
const emit = defineEmits<{ install: []; cancel: []; restart: []; details: []; later: [] }>()

const { t } = useI18n()
const titles: Record<UpdateToastKind, string> = {
  available: 'update.toast.available',
  manual: 'update.toast.available',
  downloading: 'update.toast.downloading',
  installing: 'update.toast.installing',
  installed: 'update.toast.installed',
  failed: 'update.toast.failed',
}
const title = computed(() =>
  props.kind ? t(titles[props.kind], { version: props.state.available }) : '',
)
const notes: Record<UpdateToastKind, () => string> = {
  available: () => t('update.toast.availableNote', { current: props.state.current }),
  manual: () => t('update.toast.manualNote', { current: props.state.current }),
  downloading: () =>
    t('update.step.downloading', {
      received: megabytes(props.state.receivedBytes),
      size: megabytes(props.state.sizeBytes),
    }),
  installing: () => t('update.toast.installingNote'),
  installed: () =>
    props.failure || t('update.step.restartSessions', props.state.activeSessions),
  failed: () => props.failure,
}
const note = computed(() => (props.kind ? notes[props.kind]() : ''))
const icon = computed(() => {
  if (props.kind === 'failed') return 'warning'
  return props.kind === 'installed' ? 'check' : 'download'
})
const hasLater = computed(() => props.kind !== 'downloading' && props.kind !== 'installing')
</script>

<template>
  <!-- A screen reader hears of what changes in here, and it is there before that. It hears
       the title alone: the download would have it talk without an end. -->
  <p class="said" role="status">{{ title }}</p>
  <section v-if="kind" class="update-toast" data-glass="over" :data-kind="kind" :aria-label="title">
    <GlassPlate />
    <WindowIcon class="icon" :class="kind" :name="icon" :size="20" />
    <div class="content">
      <div class="text">
        <strong aria-hidden="true">{{ title }}</strong>
        <p>{{ note }}</p>
      </div>
      <progress
        v-if="kind === 'downloading'"
        :value="downloadedPercent(state)"
        max="100"
        :aria-label="t('update.step.progress')"
      />
      <div v-if="kind !== 'installing'" class="actions">
        <!-- Keys keep the buttons apart: a focused one never turns into another. -->
        <button v-if="kind === 'available'" key="install" type="button" class="primary small" name="toast-install" @click="emit('install')">
          {{ t('update.toast.update') }}
        </button>
        <button v-if="kind === 'manual'" key="command" type="button" class="primary small" name="toast-command" @click="emit('details')">
          {{ t('update.toast.command') }}
        </button>
        <button v-if="kind === 'downloading'" key="cancel" type="button" class="small" name="toast-cancel" @click="emit('cancel')">
          {{ t('update.step.cancel') }}
        </button>
        <button v-if="kind === 'installed'" key="restart" type="button" class="primary small" name="toast-restart" @click="emit('restart')">
          {{ t('update.step.restart') }}
        </button>
        <template v-if="kind === 'failed'">
          <button key="retry" type="button" class="small" name="toast-retry" @click="emit('install')">
            {{ t('update.toast.retry') }}
          </button>
          <button key="details" type="button" class="quiet small" name="toast-details" @click="emit('details')">
            {{ t('update.toast.details') }}
          </button>
        </template>
        <button v-if="hasLater" key="later" type="button" class="quiet small" name="toast-later" @click="emit('later')">
          {{ t('update.toast.later') }}
        </button>
      </div>
    </div>
  </section>
</template>

<style scoped>
/* Over the sidebar of a narrow window (50) and under the menus (60). */
.update-toast {
  position: fixed;
  z-index: 55;
  right: 20px;
  bottom: 64px;
  display: grid;
  grid-template-columns: 20px minmax(0, 1fr);
  gap: 12px;
  width: 360px;
  padding: 14px;
  border: 1px solid var(--field-border);
  border-radius: 12px;
  background: var(--surface-raised);
  box-shadow: 0 10px 30px rgb(10 13 20 / 55%);
  animation: update-toast-in 0.2s ease-out;
}

/* The buttons of a request of the agent are in this place, and it cannot wait. */
:global(body:has(.overlays > .approval) .update-toast) {
  display: none;
}

@keyframes update-toast-in {
  from {
    transform: translateY(12px);
    opacity: 0;
  }
}

.icon {
  color: var(--you);
}

.icon.failed {
  color: var(--danger);
}

.content {
  display: grid;
  gap: 10px;
}

.text {
  display: grid;
  gap: 3px;
}

strong {
  font-size: 13px;
}

/* What apt says can be long. The details have all of it. */
.text p {
  display: -webkit-box;
  overflow: hidden;
  color: var(--text-muted);
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
}

progress {
  width: 100%;
  accent-color: var(--you);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

/* Fixed: it is under the whole window, which an absolute place would make 1px taller. */
.said {
  position: fixed;
  top: 0;
  left: 0;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  .update-toast {
    right: 8px;
    left: 8px;
    width: auto;
  }
}

@media (prefers-reduced-motion: reduce) {
  .update-toast {
    animation: none;
  }
}
</style>

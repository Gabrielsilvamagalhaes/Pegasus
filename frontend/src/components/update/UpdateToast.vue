<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { downloadedPercent, megabytes } from '../../composables/update/updateProgress'
import type { UpdateToastKind } from '../../composables/update/updateToast'
import type { UpdateState } from '../../types/update/update'
import GlassPlate from '../glass/GlassPlate.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import UpdateHighlightList from './UpdateHighlightList.vue'

/** Tells of an update in a corner of the window. It never takes the focus. */
const props = defineProps<{
  /** Null shows nothing. */
  kind: UpdateToastKind | null
  state: UpdateState
  failure: string
}>()
const emit = defineEmits<{
  install: []
  cancel: []
  restart: []
  details: []
  news: []
  later: []
}>()

const { t } = useI18n()
const titles: Record<UpdateToastKind, string> = {
  available: 'update.toast.available',
  manual: 'update.toast.available',
  downloading: 'update.toast.downloading',
  installing: 'update.toast.installing',
  installed: 'update.toast.installed',
  failed: 'update.toast.failed',
  updated: 'update.toast.updated',
}
const title = computed(() =>
  props.kind
    ? t(titles[props.kind], { version: props.state.available || props.state.current })
    : '',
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
  updated: () =>
    props.state.previous
      ? t('update.toast.updatedFromNote', { previous: props.state.previous })
      : t('update.toast.updatedNote'),
}
const note = computed(() => (props.kind ? notes[props.kind]() : ''))
const icon = computed(() => {
  if (props.kind === 'failed') return 'warning'
  return props.kind === 'installed' || props.kind === 'updated' ? 'check' : 'download'
})
const isOffer = computed(() => props.kind === 'available' || props.kind === 'manual')
const hasNews = computed(() => props.state.news.length > 0)
/** Without a text the button leaves Pegasus, and says so. */
const newsLabel = computed(() => (hasNews.value ? undefined : t('update.toast.newsOnGitHub')))
const hasLater = computed(() => props.kind !== 'downloading' && props.kind !== 'installing')
</script>

<template>
  <!-- A screen reader hears of what changes in here, and it is there before that. It hears
       the title alone: the download would have it talk without an end. -->
  <p class="said" role="status">{{ title }}</p>
  <section v-if="kind" class="corner-toast update-toast" data-glass="over" :data-kind="kind" :aria-label="title">
    <GlassPlate />
    <WindowIcon class="icon" :class="kind" :name="icon" :size="20" />
    <div class="content">
      <div class="text">
        <strong aria-hidden="true">{{ title }}</strong>
        <UpdateHighlightList v-if="isOffer && hasNews" :news="state.news" />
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
        <button
          v-if="kind === 'available' || kind === 'updated'"
          key="news"
          type="button"
          class="small"
          :class="{ primary: kind === 'updated' }"
          name="toast-news"
          :aria-label="newsLabel"
          :title="newsLabel"
          @click="emit('news')"
        >
          {{ t('update.toast.news') }}
          <WindowIcon v-if="!hasNews" name="link" :size="13" />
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
          {{ t(kind === 'updated' ? 'update.toast.dismiss' : 'update.toast.later') }}
        </button>
      </div>
    </div>
  </section>
</template>

<style scoped src="../window/cornerToast.css"></style>
<style scoped>
/* They share a corner, and a server above its limit is more urgent. */
:global(body:has(.alert-toast) .update-toast) {
  display: none;
}

.icon {
  color: var(--you);
}

.icon.failed {
  color: var(--danger);
}

progress {
  width: 100%;
  accent-color: var(--you);
}
</style>

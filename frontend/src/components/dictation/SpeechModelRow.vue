<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { receivedPercent } from '../../composables/dictation/speechModelSize'
import { useSpeechModelText } from '../../composables/dictation/useSpeechModelText'
import type { SpeechModel } from '../../types/dictation/dictation'
import WindowIcon from '../icons/WindowIcon.vue'

/** One speech model: what it is, what it is at, and what can be done with it. */
const props = defineProps<{ model: SpeechModel; isSlow: boolean }>()
const emit = defineEmits<{ download: []; cancel: []; remove: []; use: [] }>()

const { t } = useI18n()
const { status, download } = useSpeechModelText(
  () => props.model,
  () => props.isSlow,
)
const percent = computed(() => receivedPercent(props.model))
const canDownload = computed(() => ['absent', 'partial'].includes(props.model.phase))
const hasBar = computed(() => !['absent', 'ready'].includes(props.model.phase))
</script>

<template>
  <li>
    <div class="line">
      <div class="model">
        <div class="name">
          <strong>{{ model.name }}</strong>
          <span class="task">{{ t('dictation.models.task') }}</span>
          <span v-if="model.isInUse" class="used">
            <WindowIcon name="done" :size="14" />{{ t('dictation.models.inUse') }}
          </span>
        </div>
        <span class="about">{{ t('dictation.models.about', { version: model.version }) }}</span>
        <span role="status" :class="{ failure: model.failure }">{{ status }}</span>
      </div>
      <button
        v-if="canDownload"
        type="button"
        class="primary"
        name="download-speech-model"
        @click="emit('download')"
      >
        {{ download }}
      </button>
      <button
        v-if="model.phase === 'downloading'"
        type="button"
        name="cancel-speech-model"
        @click="emit('cancel')"
      >
        {{ t('dictation.models.cancel') }}
      </button>
      <template v-if="model.phase === 'ready'">
        <button v-if="!model.isInUse" type="button" name="use-speech-model" @click="emit('use')">
          {{ t('dictation.models.use') }}
        </button>
        <button type="button" name="remove-speech-model" @click="emit('remove')">
          {{ t('dictation.models.remove') }}
        </button>
      </template>
    </div>
    <div
      v-if="hasBar"
      class="bar"
      role="progressbar"
      :aria-label="t('dictation.models.progress', { name: model.name })"
      aria-valuemin="0"
      aria-valuemax="100"
      :aria-valuenow="percent"
    >
      <div :style="{ width: `${percent}%` }" />
    </div>
  </li>
</template>

<style scoped>
li {
  display: grid;
  gap: 10px;
  padding: 12px 14px;
}

.line,
.name,
.used {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
}

.line {
  gap: 10px 16px;
}

.model {
  display: grid;
  flex: 1 1 260px;
  gap: 3px;
  min-width: 0;
}

.name {
  gap: 4px 8px;
}

.name strong {
  font-weight: 600;
}

.task {
  padding: 1px 7px;
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--text-muted);
  font-size: 12px;
}

.used {
  gap: 4px;
  color: var(--you);
  font: 600 12px / 1.4 var(--font-ui);
}

.about {
  color: var(--text-muted);
}

.bar {
  height: 6px;
  overflow: hidden;
  border-radius: 3px;
  background: var(--surface-selected);
}

.bar div {
  height: 100%;
  border-radius: 3px;
  background: var(--you);
}
</style>

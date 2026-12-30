<script setup lang="ts">
import { computed, onMounted, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { phraseSeconds } from '../../composables/dictation/speechModelSize'
import type { DictationStep } from '../../composables/dictation/useDictation'
import type { SpeechModel, VoiceAnimation } from '../../types/dictation/dictation'
import WindowIcon from '../icons/WindowIcon.vue'
import FormingWords from './FormingWords.vue'
import VoiceMeter from './VoiceMeter.vue'

/** Stands where the field of the chat is while the user speaks. */
const props = defineProps<{
  step: DictationStep
  seconds: number
  level: number
  /** What was said until now, or null when it is only written at the end. */
  spoken: string | null
  animation: VoiceAnimation
  model: SpeechModel | null
  /** Why it is `failed`, or empty. */
  failureText: string
}>()
const emit = defineEmits<{ finish: []; cancel: []; again: [] }>()

/** A wait shorter than this needs no warning. */
const longWait = 5

const { t } = useI18n()
const root = useTemplateRef<HTMLElement>('root')
const done = useTemplateRef<HTMLButtonElement>('done')
const isHearing = computed(() => props.step === 'starting' || props.step === 'listening')
/** The words stay on the screen until the final text takes their place. */
const isShowingVoice = computed(
  () => isHearing.value || (props.step === 'writing' && Boolean(props.spoken)),
)
const statusText = computed(() =>
  t(props.step === 'writing' ? 'dictation.checking' : `dictation.${props.step}`),
)
const clock = computed(() => {
  const rest = String(props.seconds % 60).padStart(2, '0')
  return `${Math.floor(props.seconds / 60)}:${rest}`
})
const waitText = computed(() => {
  const wait = props.model ? phraseSeconds(props.model) : 0
  return wait > longWait ? t('dictation.writingTime', wait) : ''
})
// The button that was pressed is gone. The panel takes the focus over, also for Escape.
const takeFocus = () => (done.value ?? root.value)?.focus()
onMounted(takeFocus)
watch(isHearing, takeFocus, { flush: 'post' })
</script>

<template>
  <fieldset
    ref="root"
    class="dictation"
    :aria-label="t('dictation.title')"
    tabindex="-1"
    @keydown.esc.stop="emit('cancel')"
  >
    <template v-if="isShowingVoice">
      <FormingWords v-if="spoken !== null" :text="spoken" :is-whole="!isHearing" />
      <div class="line">
        <VoiceMeter :animation="animation" :level="level" />
        <span class="clock">{{ clock }}</span>
      </div>
      <div class="line">
        <span class="text" role="status">{{ statusText }}</span>
        <button type="button" class="small" name="cancel-dictation" @click="emit('cancel')">
          {{ t('dictation.cancel') }}
        </button>
        <button
          ref="done"
          type="button"
          class="small primary"
          name="finish-dictation"
          :aria-disabled="step !== 'listening'"
          @click="emit('finish')"
        >
          {{ t('dictation.done') }}
        </button>
      </div>
    </template>
    <div v-else-if="step === 'writing'" class="line whole">
      <span class="spinner" aria-hidden="true" />
      <div class="text" role="status">
        <span>{{ t('dictation.writing') }}</span>
        <span v-if="waitText" class="wait">{{ waitText }}</span>
      </div>
      <button type="button" class="small" name="cancel-dictation" @click="emit('cancel')">
        {{ t('dictation.cancel') }}
      </button>
    </div>
    <div v-else class="line whole">
      <WindowIcon name="warning" :size="18" class="sign" />
      <span class="text" role="alert">{{ failureText }}</span>
      <button type="button" class="small" name="cancel-dictation" @click="emit('cancel')">
        {{ t('dictation.close') }}
      </button>
      <button type="button" class="small primary" name="retry-dictation" @click="emit('again')">
        {{ t('dictation.again') }}
      </button>
    </div>
  </fieldset>
</template>

<style scoped>
.dictation {
  display: grid;
  gap: 10px;
  min-height: 90px;
  min-width: 0;
  margin: 0;
  padding: 11px 12px 8px;
  border: 0;
  outline: none;
}

.line {
  display: flex;
  gap: 8px;
  align-items: center;
}

/* As high as the two lines it takes the place of. */
.whole {
  min-height: 71px;
}

.line:has(.clock) {
  gap: 12px;
}

.text {
  display: grid;
  flex: 1;
  gap: 1px;
  min-width: 0;
}

.clock,
.wait {
  color: var(--text-muted);
}

.clock {
  flex: none;
  font-variant-numeric: tabular-nums;
}

.wait {
  font-size: 12px;
}

.sign {
  color: var(--agent);
}

[aria-disabled="true"] {
  opacity: 0.6;
}

.spinner {
  flex: none;
  width: 16px;
  height: 16px;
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

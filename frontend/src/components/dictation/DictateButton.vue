<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DictationStep } from '../../composables/dictation/useDictation'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import type { VoiceAnimation } from '../../types/dictation/dictation'
import WindowIcon from '../icons/WindowIcon.vue'
import VoiceMeter from './VoiceMeter.vue'

/** The microphone of the chat. It starts to listen, and the same button finishes. */
const props = defineProps<{ step: DictationStep; level: number; animation: VoiceAnimation }>()
const emit = defineEmits<{ start: []; finish: [] }>()

const { t } = useI18n()
const shortcuts = useShortcutStore()
const button = useTemplateRef<HTMLButtonElement>('button')
const isHearing = computed(() => props.step === 'starting' || props.step === 'listening')
const label = computed(() => t(isHearing.value ? 'dictation.finish' : 'dictation.start'))
const title = computed(() => {
  const [keys] = shortcuts.bindings.dictate
  return keys ? t('dictation.withKeys', { name: label.value, keys }) : label.value
})
const isOff = computed(() => props.step === 'starting' || props.step === 'writing')
const statusText = computed(() =>
  isHearing.value || props.step === 'writing' ? t(`dictation.${props.step}`) : '',
)
// The field is gone while the user speaks, and Escape has to be heard here.
watch(isHearing, (hears) => hears && button.value?.focus(), { flush: 'post' })

function onClick(): void {
  if (isOff.value) return
  if (isHearing.value) emit('finish')
  else emit('start')
}
</script>

<template>
  <span class="unseen" role="status">{{ statusText }}</span>
  <div v-if="isHearing" class="voice"><VoiceMeter :animation="animation" :level="level" /></div>
  <span v-else-if="step === 'writing'" class="spinner" aria-hidden="true" />
  <button
    ref="button"
    type="button"
    class="microphone"
    :class="{ hearing: isHearing }"
    :name="isHearing ? 'finish-dictation' : 'start-dictation'"
    :aria-label="label"
    :aria-disabled="isOff"
    :title="title"
    @click="onClick"
  >
    <WindowIcon name="microphone" :size="18" />
  </button>
</template>

<style scoped>
.voice {
  align-self: center;
  width: 60px;
  height: 30px;
  overflow: hidden;
}

/* The drawings are a little higher than this row. */
.voice > div {
  margin-top: -3px;
}

.microphone {
  width: 30px;
  min-height: 30px;
  padding: 0;
  border-color: transparent;
}

.hearing {
  border-color: var(--you);
  background: color-mix(in srgb, var(--you) 22%, transparent);
  color: var(--you);
}

.microphone[aria-disabled="true"] {
  opacity: 0.6;
}

.spinner {
  align-self: center;
  width: 14px;
  height: 14px;
  border: 2px solid var(--border);
  border-top-color: var(--you);
  border-radius: 50%;
  animation: turn 0.9s linear infinite;
}

.unseen {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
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

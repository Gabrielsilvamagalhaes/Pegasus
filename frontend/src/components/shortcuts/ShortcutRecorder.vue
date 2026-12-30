<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useShortcutRecorder } from '../../composables/shortcuts/useShortcutRecorder'
import { useVerdictText } from '../../composables/shortcuts/useVerdictText'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import type { KeyCombination, ShortcutSlot } from '../../types/shortcuts/shortcut'
import WindowIcon from '../icons/WindowIcon.vue'
import DialogBody from '../window/DialogBody.vue'
import RecordedKeys from './RecordedKeys.vue'

/** Asks for the keys of one slot. It is there while they are asked for. */
const props = defineProps<{ place: ShortcutSlot }>()
const emit = defineEmits<{ save: [combination: KeyCombination]; remove: []; close: [] }>()

const { t } = useI18n()
const store = useShortcutStore()
const recorder = useShortcutRecorder(props.place, () => store.bindings)
const { keys, combination, verdict, weight, canSave } = recorder
const messageText = useVerdictText(verdict, keys, combination)
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const isListening = ref(false)

const current = computed(() => store.bindings[props.place.action][props.place.index] ?? '')
const saveText = computed(() =>
  t(verdict.value?.kind === 'taken' ? 'shortcuts.recorder.useHere' : 'shortcuts.recorder.save'),
)
const messageIcon = computed(() => (weight.value === 'good' ? 'check' : 'warning'))

function save(): void {
  if (canSave.value && combination.value) emit('save', combination.value)
}

function onKeyDown(event: KeyboardEvent): void {
  const step = recorder.press(event)
  if (step === 'save') save()
  if (step === 'cancel') emit('close')
}

function onBoxBlur(): void {
  isListening.value = false
  recorder.letGo()
}

onMounted(() => {
  store.isRecording = true
  dialog.value?.showModal()
  dialog.value?.querySelector<HTMLElement>('.box')?.focus()
})
onBeforeUnmount(() => {
  store.isRecording = false
})
</script>

<template>
  <dialog ref="dialog" data-glass="over" aria-labelledby="recorder-title" @close="emit('close')">
    <DialogBody>
      <div class="heading">
        <h2 id="recorder-title">{{ t(`shortcuts.actions.${place.action}`) }}</h2>
        <p>{{ current ? t('shortcuts.recorder.now', { keys: current }) : t('shortcuts.recorder.none') }}</p>
      </div>
      <button
        type="button"
        class="box"
        name="record-keys"
        :class="[weight, { listening: isListening }]"
        :aria-label="t('shortcuts.recorder.box')"
        @click="($event.currentTarget as HTMLElement).focus()"
        @focus="isListening = true"
        @blur="onBoxBlur"
        @keydown="onKeyDown"
        @keyup="recorder.release"
      >
        <RecordedKeys
          v-if="isListening || combination"
          :keys="keys"
          :is-complete="combination !== null"
        />
        <span v-else class="asleep">{{ t('shortcuts.recorder.asleep') }}</span>
      </button>
      <p class="message" :class="weight" role="status">
        <WindowIcon v-if="weight" :name="messageIcon" :size="18" />
        <span>{{ messageText }}</span>
      </p>
      <div class="actions">
        <button v-if="current" type="button" class="quiet remove" name="remove-shortcut" @click="emit('remove')">
          {{ t('shortcuts.recorder.remove') }}
        </button>
        <button type="button" name="cancel-shortcut" @click="emit('close')">
          {{ t('shortcuts.recorder.cancel') }}
        </button>
        <button type="button" class="primary" name="save-shortcut" :disabled="!canSave" @click="save">
          {{ saveText }}
        </button>
      </div>
    </DialogBody>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(480px, 100% - 32px);
}

.heading {
  display: grid;
  gap: 2px;
}

.heading p,
.message,
.asleep {
  color: var(--text-muted);
}

.box {
  width: 100%;
  min-height: 128px;
  padding: 16px 10px;
  border-color: var(--field-border);
  border-radius: 10px;
  background: var(--surface);
  font-weight: 400;
}

.box:hover {
  background: var(--surface);
}

.box:focus-visible {
  outline-offset: 0;
}

.listening,
.good {
  border-color: var(--you);
}

.box.warning {
  --key-line: var(--agent);

  border-color: var(--agent);
}

.box.refused {
  --key-line: var(--danger);

  border-color: var(--danger);
  animation: recorder-refuse 0.3s;
}

@keyframes recorder-refuse {
  20%,
  60% {
    transform: translateX(-6px);
  }

  40%,
  80% {
    transform: translateX(6px);
  }
}

/* As high as its longest text, so that the buttons stay where they are. */
.message {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  min-height: 38px;
}

.message.good,
.message.warning {
  color: var(--text);
}

.message.refused {
  color: var(--danger);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
}

.remove {
  margin-right: auto;
}

@media (prefers-reduced-motion: reduce) {
  .box.refused {
    animation: none;
  }
}
</style>

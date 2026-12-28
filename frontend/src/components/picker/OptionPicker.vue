<script setup lang="ts">
import { useId, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePickedOption } from '../../composables/picker/usePickedOption'
import type { PickerOption } from '../../types/picker/pickerOption'
import WindowIcon from '../icons/WindowIcon.vue'
import PickerLine from './PickerLine.vue'

const props = defineProps<{
  /** The name of the text field. */
  name: string
  label: string
  options: readonly PickerOption[]
  /** Said when nothing fits what was typed. */
  empty: string
  /** What Enter does with an option. */
  hint: string
}>()
/** `submit` is Enter with nothing to pick. */
const emit = defineEmits<{ pick: [option: PickerOption]; submit: [] }>()
/** What stands under the options. */
defineSlots<{ default?(): unknown }>()
const typed = defineModel<string>({ required: true })

const { t } = useI18n()
const listId = useId()
const field = useTemplateRef<HTMLInputElement>('field')
const list = useTemplateRef<HTMLElement>('list')
const { current, pointAt, onKeydown } = usePickedOption(
  () => props.options,
  (option) => emit('pick', option),
  () => emit('submit'),
)
const optionId = (option: PickerOption) => `${listId}-${option.key}`

watch(
  current,
  () => list.value?.querySelector('[aria-selected=true]')?.scrollIntoView?.({ block: 'nearest' }),
  { flush: 'post' },
)
// It never takes the focus by itself: it can appear while the user types elsewhere.
defineExpose({ focus: () => field.value?.focus() })
</script>

<template>
  <div class="picker">
    <div class="field">
      <WindowIcon name="search" />
      <input
        ref="field"
        v-model="typed"
        :name="name"
        role="combobox"
        autocomplete="off"
        spellcheck="false"
        aria-expanded="true"
        :aria-controls="listId"
        :aria-activedescendant="current ? optionId(current) : undefined"
        :aria-label="label"
        :placeholder="label"
        @keydown="onKeydown"
      />
    </div>
    <div v-show="options.length" :id="listId" ref="list" role="listbox" :aria-label="label">
      <PickerLine
        v-for="option in options"
        :id="optionId(option)"
        :key="option.key"
        :option="option"
        :current="option.key === current?.key"
        @pointermove="pointAt(option)"
        @click="emit('pick', option)"
      />
    </div>
    <slot />
    <p v-if="empty" class="empty">{{ empty }}</p>
    <p class="keys">
      <span><kbd>{{ t('picker.move') }}</kbd> {{ t('picker.toMove') }}</span>
      <span><kbd>{{ t('picker.enter') }}</kbd> {{ hint }}</span>
    </p>
  </div>
</template>

<style scoped>
.picker {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  border: 1px solid var(--you);
  border-radius: 12px;
  background: var(--surface-raised);
}

.field {
  display: flex;
  flex: none;
  gap: 14px;
  align-items: center;
  height: 54px;
  padding: 0 18px;
  border-bottom: 1px solid var(--border);
  color: var(--text-muted);
}

/* The frame around it all shows the focus. */
input {
  height: 100%;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  font: 400 16px / 1.4 var(--font-terminal);
}

[role="listbox"] {
  min-height: 0;
  padding: 6px;
  overflow-y: auto;
}

.empty {
  padding: 14px 18px;
  color: var(--text-muted);
}

.keys {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 4px 18px;
  padding: 10px 16px;
  border-top: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 12px;
}

kbd {
  color: var(--text);
  font: 400 12px / 1.4 var(--font-terminal);
}

@media (max-height: 460px) {
  .keys {
    display: none;
  }
}
</style>

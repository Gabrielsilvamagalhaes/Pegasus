<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  hexColorOf,
  isLightColor,
  lowestContrast,
  readableColor,
  readableContrast,
} from '../../services/themes/hexColor'
import type { HexColor, Theme, WindowColorName } from '../../types/themes/theme'
import WindowIcon from '../icons/WindowIcon.vue'
import ColorSwatch from './ColorSwatch.vue'

/** One color of the window, to type or to pick, and a word when it cannot be read. */
const props = defineProps<{ name: WindowColorName; colors: Theme['window'] }>()
const emit = defineEmits<{ change: [color: HexColor] }>()

const { t } = useI18n()
const color = computed(() => props.colors[props.name])
const typed = ref(color.value as string)
watch(color, (changed) => {
  if (hexColorOf(typed.value) !== changed) typed.value = changed
})

const label = computed(() => t(`themes.window.${props.name}`))
const grounds = computed(() => [props.colors.surface, props.colors.raised])
const contrast = computed(() => lowestContrast(color.value, grounds.value))
const isGround = computed(() => props.name === 'surface' || props.name === 'raised')
const isHardToRead = computed(() => !isGround.value && contrast.value < readableContrast)
// Rounded down, or 4.49 would read as the 4.5 that it is not.
const shownContrast = computed(() => (Math.floor(contrast.value * 10) / 10).toFixed(1))

function onCodeInput(): void {
  const wanted = hexColorOf(typed.value.trim())
  if (wanted) emit('change', wanted)
}

function onFixClick(): void {
  const towards = isLightColor(props.colors.surface) ? '#000000' : '#ffffff'
  emit('change', readableColor(color.value, towards, grounds.value))
}
</script>

<template>
  <div class="field">
    <span class="label">{{ label }}</span>
    <input
      v-model="typed"
      :name="`code-${name}`"
      :aria-label="t('themes.editor.code', { name: label })"
      maxlength="7"
      spellcheck="false"
      autocomplete="off"
      @input="onCodeInput"
      @blur="typed = color"
    />
    <ColorSwatch
      :name="`color-${name}`"
      :label="label"
      :model-value="color"
      @update:model-value="emit('change', $event)"
    />
    <div v-if="isHardToRead" class="warning" role="status">
      <WindowIcon name="warning" :size="15" />
      <span>{{ t('themes.editor.low', { contrast: shownContrast, needed: readableContrast }) }}</span>
      <button type="button" class="small" :name="`fix-${name}`" @click="onFixClick">
        {{ t('themes.editor.fix') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.field {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 84px 30px;
  gap: 4px 10px;
  align-content: start;
  align-items: center;
}

input {
  min-height: 30px;
  padding: 0 8px;
  background: transparent;
  font: 400 12px var(--font-terminal);
}

.warning {
  display: flex;
  grid-column: 1 / -1;
  gap: 6px;
  align-items: center;
  font-size: 12px;
}

.warning svg {
  color: var(--agent);
}

.warning span {
  flex: 1;
}

.warning button {
  min-height: 24px;
}
</style>

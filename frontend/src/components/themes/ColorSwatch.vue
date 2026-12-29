<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { hexColorOf } from '../../services/themes/hexColor'
import type { HexColor } from '../../types/themes/theme'

/** A color that opens the color picker of the system. */
defineProps<{ name: string; label: string }>()
const color = defineModel<HexColor>({ required: true })

const { t } = useI18n()

function onColorPick(event: Event): void {
  const picked = hexColorOf((event.target as HTMLInputElement).value)
  if (picked) color.value = picked
}
</script>

<template>
  <span class="swatch" :style="{ background: color }">
    <input
      type="color"
      :name="name"
      :value="color"
      :aria-label="t('themes.editor.choose', { name: label })"
      @input="onColorPick"
    />
  </span>
</template>

<style scoped>
.swatch {
  position: relative;
  display: block;
  min-width: 30px;
  height: 30px;
  border: 1px solid var(--field-border);
  border-radius: 7px;
}

.swatch:focus-within {
  outline: 2px solid var(--you);
  outline-offset: 2px;
}

/* The picker of the system has its own frame, which every system draws in another way. */
input {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  min-height: 0;
  padding: 0;
  opacity: 0;
  cursor: pointer;
}
</style>

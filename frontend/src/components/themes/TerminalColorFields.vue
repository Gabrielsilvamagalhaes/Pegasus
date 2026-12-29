<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import {
  type HexColor,
  type TerminalColorName,
  type Theme,
  terminalColorNames,
} from '../../types/themes/theme'
import ColorSwatch from './ColorSwatch.vue'

/** The sixteen colors of a terminal, the bright ones under the others. */
defineProps<{ colors: Theme['terminal'] }>()
const emit = defineEmits<{ change: [name: TerminalColorName, color: HexColor] }>()

const { t } = useI18n()
const plainNames = terminalColorNames.slice(0, 8)
const swatches = terminalColorNames.map((name, at) => {
  const plain = t(`themes.terminal.${plainNames[at % 8]}`)
  if (at < 8) return { name, caption: plain, label: plain }
  const label = t('themes.terminal.brightName', { name: plain.toLowerCase() })
  return { name, caption: t('themes.terminal.bright'), label }
})
</script>

<template>
  <div class="colors">
    <div v-for="{ name, caption, label } in swatches" :key="name">
      <ColorSwatch
        :name="`color-${name}`"
        :label="label"
        :model-value="colors[name]"
        @update:model-value="emit('change', name, $event)"
      />
      <span aria-hidden="true">{{ caption }}</span>
    </div>
  </div>
</template>

<style scoped>
.colors {
  display: grid;
  grid-template-columns: repeat(8, minmax(0, 1fr));
  gap: 10px 8px;
}

.colors > div {
  display: grid;
  gap: 4px;
  color: var(--text-muted);
  font-size: 12px;
  text-align: center;
}

@media (max-width: 760px) {
  .colors {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}
</style>

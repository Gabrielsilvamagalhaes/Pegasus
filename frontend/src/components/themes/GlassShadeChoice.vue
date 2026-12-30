<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { glassThemeIds } from '../../services/themes/builtInThemes'
import { themeStorageKey } from '../../services/themes/themeStorage'
import { useThemeStore } from '../../stores/themes/useThemeStore'

/** Dark or light, for the one theme that comes in both. */
const { t } = useI18n()
const storage = injectRequired(themeStorageKey)
const store = useThemeStore()
const shades = ['dark', 'light'] as const
</script>

<template>
  <fieldset data-glass-thumb :aria-label="t('themes.glass.title')">
    <button
      v-for="shade in shades"
      :key="shade"
      type="button"
      class="quiet"
      :name="`glass-${shade}`"
      :aria-pressed="store.chosen.id === glassThemeIds[shade]"
      @click="store.choose(storage, glassThemeIds[shade])"
    >
      {{ t(`themes.glass.${shade}`) }}
    </button>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: flex;
  gap: 2px;
  justify-self: start;
  padding: 2px;
  border-radius: 999px;
  background: var(--surface-raised);
}

button {
  min-height: 28px;
  border-radius: 999px;
}

button[aria-pressed="true"] {
  background: var(--surface-selected);
}
</style>

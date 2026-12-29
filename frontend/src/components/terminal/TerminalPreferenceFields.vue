<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useTerminalFontSize } from '../../composables/terminal/useTerminalFontSize'
import { injectRequired } from '../../services/injectRequired'
import { fontSizeStorageKey } from '../../services/terminal/fontSizeStorage'
import { terminalPreferencesStorageKey } from '../../services/terminal/terminalPreferencesStorage'
import { useTerminalPreferencesStore } from '../../stores/terminal/useTerminalPreferencesStore'
import { cursorShapes, type TerminalPreferences } from '../../types/terminal/terminalPreferences'
import SettingLine from '../settings/SettingLine.vue'
import SettingSwitch from '../settings/SettingSwitch.vue'
import FontSizeButtons from './FontSizeButtons.vue'
import TerminalPreview from './TerminalPreview.vue'

const { t } = useI18n()
const storage = injectRequired(terminalPreferencesStorageKey)
const store = useTerminalPreferencesStore()
store.load(storage)
const fontSize = useTerminalFontSize(injectRequired(fontSizeStorageKey))
const change = (wanted: Partial<TerminalPreferences>) => store.change(storage, wanted)
</script>

<template>
  <section>
    <h2>{{ t('settings.terminal.title') }}</h2>
    <TerminalPreview :font-size="fontSize.size()" :preferences="store.chosen" />
    <SettingLine>
      <template #name>{{ t('settings.terminal.fontSize') }}</template>
      <div class="size">
        <FontSizeButtons>
          <output data-field="font-size">{{ t('settings.terminal.pixels', { size: fontSize.size() }) }}</output>
        </FontSizeButtons>
      </div>
    </SettingLine>
    <SettingLine>
      <template #name>{{ t('settings.terminal.cursor') }}</template>
      <fieldset class="shapes" :aria-label="t('settings.terminal.cursor')">
        <button
          v-for="shape in cursorShapes"
          :key="shape"
          type="button"
          class="quiet small"
          :name="`cursor-${shape}`"
          :aria-pressed="store.chosen.cursorShape === shape"
          @click="change({ cursorShape: shape })"
        >
          {{ t(`settings.terminal.shapes.${shape}`) }}
        </button>
      </fieldset>
    </SettingLine>
    <SettingSwitch
      name="cursor-blink"
      :label="t('settings.terminal.blink')"
      :checked="store.chosen.isCursorBlinking"
      @change="(isCursorBlinking) => change({ isCursorBlinking })"
    />
    <SettingSwitch
      name="copy-selection"
      :label="t('settings.terminal.copySelection')"
      :note="t('settings.terminal.copySelectionNote')"
      :checked="store.chosen.copiesSelection"
      @change="(copiesSelection) => change({ copiesSelection })"
    />
  </section>
</template>

<style scoped>
.size {
  display: flex;
  gap: 6px;
  align-items: center;
}

.size :deep(button) {
  border-color: var(--field-border);
}

output {
  min-width: 48px;
  text-align: center;
}

.shapes {
  display: flex;
  gap: 2px;
  padding: 2px;
  border-radius: 9px;
  background: var(--surface-raised);
}

.shapes button {
  border-radius: 7px;
}

.shapes button[aria-pressed="true"] {
  background: var(--surface-selected);
}
</style>

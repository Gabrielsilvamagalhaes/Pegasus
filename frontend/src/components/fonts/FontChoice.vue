<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { fontStorageKey } from '../../services/fonts/fontStorage'
import { fontStackOf } from '../../services/fonts/paintFont'
import { injectRequired } from '../../services/injectRequired'
import { useFontStore } from '../../stores/fonts/useFontStore'
import { fontFamilies } from '../../types/fonts/font'
import WindowIcon from '../icons/WindowIcon.vue'
import SettingSwitch from '../settings/SettingSwitch.vue'
import FontSample from './FontSample.vue'

/** The font of the terminal, files and commands, and of the whole window if wanted. */
const { t } = useI18n()
const storage = injectRequired(fontStorageKey)
const store = useFontStore()
</script>

<template>
  <section aria-labelledby="font-title">
    <h2 id="font-title">{{ t('fonts.title') }}</h2>
    <div class="choice">
      <fieldset class="families" aria-labelledby="font-title">
        <button
          v-for="family in fontFamilies"
          :key="family"
          type="button"
          class="quiet"
          :name="`font-${family}`"
          :aria-pressed="store.chosen.family === family"
          :style="{ fontFamily: fontStackOf(family) }"
          @click="store.change(storage, { family })"
        >
          <span class="name">{{ family }}</span>
          <WindowIcon v-if="store.chosen.family === family" class="chosen" name="done" :size="16" />
        </button>
      </fieldset>
      <FontSample />
    </div>
    <SettingSwitch
      name="font-whole-window"
      :label="t('fonts.wholeWindow')"
      :note="t('fonts.wholeWindowNote')"
      :checked="store.chosen.isInWholeWindow"
      @change="(isInWholeWindow) => store.change(storage, { isInWholeWindow })"
    />
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 12px;
}

.choice {
  display: grid;
  grid-template-columns: minmax(0, 220px) minmax(0, 1fr);
  gap: 16px;
}

.families {
  display: grid;
  gap: 2px;
  align-content: start;
}

.families button {
  justify-content: start;
  min-height: 34px;
  padding: 0 10px;
  font-size: 14px;
  font-weight: 400;
}

.families button[aria-pressed="true"] {
  background: var(--surface-selected);
}

.name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chosen {
  color: var(--you);
}

@media (max-width: 760px) {
  .choice {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

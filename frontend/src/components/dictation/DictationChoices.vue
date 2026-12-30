<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { spokenLanguage } from '../../composables/dictation/spokenLanguage'
import { useDictationPreferencesStore } from '../../stores/dictation/useDictationPreferencesStore'
import { voiceAnimations } from '../../types/dictation/dictation'
import DropdownField from '../dropdown/DropdownField.vue'
import SettingLine from '../settings/SettingLine.vue'
import VoiceMeter from './VoiceMeter.vue'

/** The language the user speaks, and what moves while they do. */
const props = defineProps<{ languages: readonly string[] }>()

const { t, locale } = useI18n()
const preferences = useDictationPreferencesStore()
const language = computed(() => spokenLanguage(preferences.chosen.language, props.languages))
const languageOptions = computed(() => {
  const names = new Intl.DisplayNames([locale.value], { type: 'language' })
  return props.languages
    .map((code) => ({ value: code, text: names.of(code) ?? code }))
    .sort((one, other) => one.text.localeCompare(other.text, locale.value))
})
</script>

<template>
  <SettingLine>
    <template #name>{{ t('dictation.language') }}</template>
    <DropdownField
      class="language"
      name="dictation-language"
      :label="t('dictation.language')"
      :options="languageOptions"
      :value="language"
      @choose="(chosen) => preferences.change({ language: chosen })"
    />
  </SettingLine>
  <SettingLine>
    <template #name>{{ t('dictation.animation.label') }}</template>
    <fieldset class="animations" :aria-label="t('dictation.animation.label')">
      <button
        v-for="animation in voiceAnimations"
        :key="animation"
        type="button"
        class="quiet small"
        :name="`voice-${animation}`"
        :aria-pressed="preferences.chosen.animation === animation"
        @click="preferences.change({ animation })"
      >
        {{ t(`dictation.animation.${animation}`) }}
      </button>
    </fieldset>
  </SettingLine>
  <div class="preview"><VoiceMeter :animation="preferences.chosen.animation" :level="0.8" /></div>
</template>

<style scoped>
.language {
  width: 180px;
}

.animations {
  display: flex;
  gap: 2px;
  padding: 2px;
  border-radius: 9px;
  background: var(--surface-raised);
}

.animations button {
  border-radius: 7px;
}

.animations button[aria-pressed="true"] {
  background: var(--surface-selected);
}

.preview {
  padding: 8px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
}
</style>

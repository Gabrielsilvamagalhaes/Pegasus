<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { openingStorageKey } from '../../services/opening/openingStorage'
import SettingSwitch from '../settings/SettingSwitch.vue'

/** Whether Pegasus opens with its animation. Counts from the next time on. */
const { t } = useI18n()
const storage = injectRequired(openingStorageKey)
const isOn = ref(storage.load())

function onChange(wanted: boolean): void {
  storage.save(wanted)
  isOn.value = wanted
}
</script>

<template>
  <section>
    <h2>{{ t('opening.setting.title') }}</h2>
    <SettingSwitch
      name="opening-animation"
      :label="t('opening.setting.label')"
      :note="t('opening.setting.note')"
      :checked="isOn"
      @change="onChange"
    />
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 12px;
}
</style>

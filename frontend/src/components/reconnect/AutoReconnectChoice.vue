<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AutoReconnectStorage } from '../../services/reconnect/autoReconnectStorage'
import { useAutoReconnectStore } from '../../stores/reconnect/useAutoReconnectStore'
import SettingSwitch from '../settings/SettingSwitch.vue'

const props = defineProps<{ storage: AutoReconnectStorage }>()

const { t } = useI18n()
const choice = useAutoReconnectStore()
choice.load(props.storage)
</script>

<template>
  <section>
    <h2>{{ t('reconnect.setting.title') }}</h2>
    <SettingSwitch
      name="auto-reconnect"
      :label="t('reconnect.setting.label')"
      :note="t('reconnect.setting.note')"
      :checked="choice.isOn"
      @change="(isOn) => choice.change(storage, isOn)"
    />
  </section>
</template>

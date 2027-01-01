<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { LastTabsStorage } from '../../services/lasttabs/lastTabsStorage'
import { useLastTabsStore } from '../../stores/lasttabs/useLastTabsStore'
import SettingSwitch from '../settings/SettingSwitch.vue'

/** Whether the tabs of the last time come back. */
const props = defineProps<{ storage: LastTabsStorage }>()

const { t } = useI18n()
const store = useLastTabsStore()
store.load(props.storage)
</script>

<template>
  <section>
    <h2>{{ t('lasttabs.setting.title') }}</h2>
    <SettingSwitch
      name="reopen-tabs"
      :label="t('lasttabs.setting.label')"
      :note="t('lasttabs.setting.note')"
      :checked="store.isOn"
      @change="(isOn) => store.choose(storage, isOn)"
    />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWindowClosing } from '../../composables/tray/useWindowClosing'
import { useFailureText } from '../../composables/useFailureText'
import type { TrayService } from '../../services/tray/trayService'
import SettingSwitch from '../settings/SettingSwitch.vue'

const props = defineProps<{ service: TrayService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { state, failure, choose } = useWindowClosing(props.service)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <section>
    <h2>{{ t('tray.title') }}</h2>
    <!-- Without a tray the box is off whatever is saved: that is what closing does. -->
    <SettingSwitch
      v-if="state"
      name="keep-running"
      :label="t('tray.keepRunning')"
      :note="t(state.isAvailable ? 'tray.note' : 'tray.unavailable')"
      :checked="state.isAvailable && state.keepsRunning"
      :disabled="!state.isAvailable"
      @change="choose"
    />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </section>
</template>

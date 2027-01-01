<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { UpdateService } from '../../services/update/updateService'
import { useUpdateStore } from '../../stores/update/useUpdateStore'
import SettingLine from '../settings/SettingLine.vue'
import SettingSwitch from '../settings/SettingSwitch.vue'

const props = defineProps<{ service: UpdateService }>()

const { t } = useI18n()
const textOf = useFailureText()
const updates = useUpdateStore()
const { state, failure, check, setAutomatic } = updates.updateOf(props.service)

const versionText = computed(() => {
  const version = state.value?.current
  if (state.value?.updatable) return t('update.row.current', { version })
  return version ? t('update.row.developmentVersion', { version }) : t('update.row.development')
})
const isBusy = computed(() => state.value?.phase !== 'idle')
const statusText = computed(() => {
  if (!state.value?.updatable) return ''
  if (state.value.phase === 'checking') return t('update.step.checking')
  const { available, checked } = state.value
  if (available) return t('update.toast.available', { version: available })
  return t(checked ? 'update.step.latest' : 'update.step.unknown')
})
const failureText = computed(() => {
  const shown = failure.value ?? state.value?.failure
  return shown ? textOf(shown) : ''
})
</script>

<template>
  <section v-if="state">
    <h2>{{ t('settings.updates') }}</h2>
    <SettingLine>
      <template #name>
        <div>{{ versionText }}</div>
        <div v-if="statusText" class="status" role="status">{{ statusText }}</div>
      </template>
      <button v-if="state.news.length" type="button" name="read-news" @click="updates.isReading = true">
        {{ t('update.toast.news') }}
      </button>
      <button v-if="state.updatable" type="button" name="check-update" :disabled="isBusy" @click="check()">
        {{ t('update.step.check') }}
      </button>
    </SettingLine>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <SettingSwitch
      v-if="state.updatable"
      name="automatic-update-checks"
      :label="t('update.automatic')"
      :note="t('update.automaticNote')"
      :checked="state.automatic"
      @change="setAutomatic"
    />
  </section>
</template>

<style scoped>
.status {
  color: var(--text-muted);
}

/* The lines of apt stay apart. */
.failure {
  white-space: pre-line;
}
</style>

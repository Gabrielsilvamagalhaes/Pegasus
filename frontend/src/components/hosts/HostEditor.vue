<script setup lang="ts">
import { type Component, computed, provide } from 'vue'
import { useI18n } from 'vue-i18n'
import { hostFormSectionKey, useHostForm } from '../../composables/hosts/useHostForm'
import { useFailureText } from '../../composables/useFailureText'
import { hostServiceKey } from '../../services/hosts/hostService'
import { injectRequired } from '../../services/injectRequired'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { Host } from '../../types/hosts/host'
import HostFieldInputs from './HostFieldInputs.vue'
import { hostFormSections } from './hostFormSections'
import { hostSettingsSections } from './hostSettingsSections'

const props = withDefaults(
  defineProps<{
    host: Host | null
    formSections?: readonly Component[]
    settingsSections?: readonly Component[]
  }>(),
  { formSections: () => hostFormSections, settingsSections: () => hostSettingsSections },
)
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(hostServiceKey)
const store = useHostStore()
const { fields, saved, saving, failure, section, submit } = useHostForm(
  props.host,
  (id, details) => store.save(service, id, details),
)
provide(hostFormSectionKey, section)

const titleText = computed(() => t(props.host ? 'hosts.form.editTitle' : 'hosts.form.newTitle'))
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

async function onHostSubmit(): Promise<void> {
  if (await submit()) emit('close')
}
</script>

<template>
  <div class="host-layer editor">
    <!-- novalidate: the backend names the received value, the browser would not. -->
    <form novalidate @submit.prevent="onHostSubmit">
      <h1>{{ titleText }}</h1>
      <HostFieldInputs :fields="fields" />
      <component :is="extra" v-for="(extra, index) in formSections" :key="index" :host="saved" />
      <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
      <div class="actions">
        <button type="submit" :disabled="saving">{{ t('hosts.form.save') }}</button>
        <button type="button" name="close" :disabled="saving" @click="emit('close')">
          {{ t('hosts.form.cancel') }}
        </button>
      </div>
    </form>
    <template v-if="saved">
      <component :is="extra" v-for="(extra, index) in settingsSections" :key="index" :host="saved" />
    </template>
  </div>
</template>

<style scoped>
.editor {
  z-index: 30;
  padding: 24px max(16px, 50% - 210px);
}

form {
  display: grid;
  gap: 14px;
}

h1 {
  margin: 0;
  font-size: 20px;
}

.failure {
  margin: 0;
  color: var(--danger);
  overflow-wrap: anywhere;
}

.actions {
  display: flex;
  gap: 10px;
}

button {
  padding: 8px 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

button[type='submit'] {
  border-color: var(--accent);
  background: var(--accent);
  color: var(--accent-text);
  font-weight: 600;
}
</style>

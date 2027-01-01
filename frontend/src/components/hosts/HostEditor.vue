<script setup lang="ts">
import { type Component, computed, provide, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { hostFormSectionKey, hostFormSubjectKey, useHostForm } from '../../composables/hosts/useHostForm'
import { useLeftUntouched } from '../../composables/hosts/useLeftUntouched'
import { useHostTrial } from '../../composables/hosttrial/useHostTrial'
import { useFailureText } from '../../composables/useFailureText'
import { hostServiceKey } from '../../services/hosts/hostService'
import { hostTrialServiceKey } from '../../services/hosttrial/hostTrialService'
import { injectRequired } from '../../services/injectRequired'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { Host, HostDetails } from '../../types/hosts/host'
import HostIconField from '../hosticons/HostIconField.vue'
import HostEditorHeader from './HostEditorHeader.vue'
import HostFieldInputs from './HostFieldInputs.vue'
import { hostAccessSections, hostFormSections, hostPolicySections } from './hostFormSections'
import { hostSettingsSections } from './hostSettingsSections'

const props = withDefaults(
  defineProps<{
    host: Host | null
    /** What is already known of a new host. */
    draft?: Partial<HostDetails>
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
const { fields, saved, saving, failure, section, submit, candidate } = useHostForm(
  props.host,
  (id, details) => store.save(service, id, details),
  props.draft,
  onFormInput,
)
provide(hostFormSectionKey, section)
provide(hostFormSubjectKey, { name: () => fields.name.trim() || fields.address.trim(), candidate })
const trial = useHostTrial(injectRequired(hostTrialServiceKey), candidate)

const formId = 'host-form'
const isTouched = ref(false)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
useLeftUntouched(
  () => isTouched.value,
  () => emit('close'),
)

function onFormInput(): void {
  isTouched.value = true
  trial.forget()
}

async function onHostSubmit(): Promise<void> {
  if (await submit()) emit('close')
}
</script>

<template>
  <div class="host-layer editor" @input="onFormInput">
    <HostEditorHeader
      :host="host"
      :form-id="formId"
      :saving="saving"
      :touched="isTouched"
      :failure="failureText"
      :trial="trial"
      @close="emit('close')"
    />
    <div class="content">
      <component :is="extra" v-for="(extra, index) in hostAccessSections" :key="index" :host="saved" />
      <div class="columns" :class="{ alone: !saved }">
        <div class="column">
          <!-- novalidate: the backend names the received value, the browser would not. -->
          <form :id="formId" novalidate @submit.prevent="onHostSubmit">
            <h2>{{ t('hosts.form.connection') }}</h2>
            <HostFieldInputs :fields="fields">
              <template #icon><HostIconField :host="saved" /></template>
            </HostFieldInputs>
            <component :is="extra" v-for="(extra, index) in formSections" :key="index" :host="saved" />
          </form>
          <!-- What is typed here is not of this form. -->
          <div v-if="saved" class="at-once" @input.stop>
            <p>{{ t('hosts.form.atOnce') }}</p>
            <component :is="extra" v-for="(extra, index) in settingsSections" :key="index" :host="saved" />
          </div>
        </div>
        <div v-if="saved" class="column">
          <component :is="extra" v-for="(extra, index) in hostPolicySections" :key="index" :host="saved" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.editor {
  z-index: 30;
}

.content,
.column,
form,
.at-once {
  display: grid;
  gap: 18px;
  align-content: start;
}

.content {
  max-width: 1100px;
  padding: 16px 18px 28px;
}

.columns {
  display: grid;
  grid-template-columns: minmax(0, 5fr) minmax(0, 7fr);
  gap: 32px;
  align-items: start;
}

.alone {
  grid-template-columns: minmax(0, 460px);
}

.column + .column {
  gap: 24px;
}

form {
  gap: 12px;
}

.at-once {
  padding-top: 18px;
  border-top: 1px solid var(--border);
}

.at-once > p {
  color: var(--text-muted);
}

@media (max-width: 760px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
    gap: 24px;
  }

  .content {
    padding: 14px 14px 24px;
  }
}
</style>

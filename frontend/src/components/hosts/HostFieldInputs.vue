<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HostFields } from '../../composables/hosts/useHostForm'

/** `fields` is the form's reactive object, edited in place. */
const props = defineProps<{ fields: HostFields }>()

const { t } = useI18n()
const firstInput = useTemplateRef<HTMLInputElement>('firstInput')
const inputs = props.fields

onMounted(() => firstInput.value?.focus())
</script>

<template>
  <label>
    {{ t('hosts.form.name') }}
    <input ref="firstInput" v-model="inputs.name" name="host-name" spellcheck="false" />
  </label>
  <label>
    {{ t('hosts.form.address') }}
    <input v-model="inputs.address" name="host-address" spellcheck="false" />
  </label>
  <label>
    {{ t('hosts.form.port') }}
    <input v-model="inputs.port" name="host-port" inputmode="numeric" />
  </label>
  <label>
    {{ t('hosts.form.user') }}
    <input v-model="inputs.user" name="host-user" spellcheck="false" />
  </label>
  <label>
    {{ t('hosts.form.tags') }}
    <input v-model="inputs.tags" name="host-tags" spellcheck="false" />
  </label>
</template>

<style scoped>
label {
  display: grid;
  gap: 4px;
  color: var(--text-muted);
}

input {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostFormSection } from '../../composables/hosts/useHostForm'
import { useHostAuthentication } from '../../composables/keyauth/useHostAuthentication'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { keyAuthServiceKey } from '../../services/keyauth/keyAuthService'
import type { Host } from '../../types/hosts/host'
import type { AuthMethod } from '../../types/keyauth/authentication'
import HeldKeysField from './HeldKeysField.vue'
import KeyFileField from './KeyFileField.vue'

const props = defineProps<{ host: Host | null }>()

const methods: readonly AuthMethod[] = ['password', 'key', 'ssh-agent']
const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(keyAuthServiceKey)
const form = useHostFormSection()
const { method, keyPath, heldKey, ready, failure } = useHostAuthentication(
  service,
  form,
  props.host?.id ?? null,
)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <fieldset :disabled="!ready">
    <legend>{{ t('keyauth.section.title') }}</legend>
    <label v-for="choice in methods" :key="choice" class="choice">
      <input v-model="method" type="radio" name="auth-method" :value="choice" />
      {{ t(`keyauth.section.${choice}`) }}
    </label>
    <KeyFileField
      v-if="method === 'key'"
      v-model="keyPath"
      :service="service"
      @replaced="form.noteChange"
    />
    <HeldKeysField v-if="method === 'ssh-agent'" v-model="heldKey" />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: grid;
  gap: 6px;
  color: var(--text-muted);
}

legend {
  margin-bottom: 6px;
  padding: 0;
}

.choice {
  display: flex;
  gap: 8px;
  align-items: center;
}
</style>

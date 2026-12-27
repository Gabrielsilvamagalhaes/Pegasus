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

const props = defineProps<{ host: Host | null }>()

const methods: readonly AuthMethod[] = ['password', 'key']
const { t } = useI18n()
const textOf = useFailureText()
const { method, keyPath, ready, failure } = useHostAuthentication(
  injectRequired(keyAuthServiceKey),
  useHostFormSection(),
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
    <template v-if="method === 'key'">
      <label class="path">
        {{ t('keyauth.section.path') }}
        <input v-model="keyPath" type="text" name="key-path" autocomplete="off" spellcheck="false" />
      </label>
      <p>{{ t('keyauth.section.hint') }}</p>
    </template>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: grid;
  gap: 6px;
  margin: 0;
  padding: 0;
  border: 0;
  color: var(--text-muted);
}

.choice {
  display: flex;
  gap: 8px;
  align-items: center;
}

.path {
  display: grid;
  gap: 4px;
}

.path input {
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
}

p {
  margin: 0;
}

.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
}
</style>

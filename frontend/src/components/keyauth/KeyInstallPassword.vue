<script setup lang="ts">
import { useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFormSecret } from '../../composables/secretentry/useFormSecret'

/** Asks for the password of a host once, to put a key on it. */
const props = defineProps<{ user: string; host: string }>()
const emit = defineEmits<{ submit: [password: string] }>()

const { t } = useI18n()
const form = useTemplateRef<HTMLFormElement>('form')
// Read from the element, so the password never becomes reactive state.
const input = useTemplateRef<HTMLInputElement>('input')
useFormSecret(form, () => ({ id: 'install-password', name: props.host }))

function onPasswordSubmit(): void {
  if (input.value?.value) emit('submit', input.value.value)
}
</script>

<template>
  <form ref="form" @submit.prevent="onPasswordSubmit">
    <label>
      {{ t('keyauth.install.password', { user, host }) }}
      <input ref="input" type="password" name="install-password" autocomplete="off" />
    </label>
    <button type="submit" name="install-with-password">{{ t('keyauth.install.submit') }}</button>
  </form>
</template>

<style scoped>
form {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: flex-end;
}

label {
  display: grid;
  flex: 1 1 200px;
  gap: 6px;
  color: var(--text-muted);
}
</style>

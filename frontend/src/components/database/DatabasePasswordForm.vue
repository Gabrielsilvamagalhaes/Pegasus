<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFormSecret } from '../../composables/secretentry/useFormSecret'

/** Asks for the password of a connection. It stays in the field until it is sent. */
const props = defineProps<{ user: string; name: string; isMissing: boolean }>()
const emit = defineEmits<{ submit: [password: string, remembers: boolean]; edit: [] }>()

const { t } = useI18n()
const form = useTemplateRef<HTMLFormElement>('form')
const password = useTemplateRef<HTMLInputElement>('password')
const remembers = ref(true)

function onPasswordSubmit(): void {
  emit('submit', password.value?.value ?? '', remembers.value)
}
useFormSecret(form, () => ({ id: 'database-password-again', name: props.name }))
onMounted(() => password.value?.focus())
</script>

<template>
  <form ref="form" @submit.prevent="onPasswordSubmit">
    <h2>{{ t('database.state.passwordTitle', { user }) }}</h2>
    <p v-if="isMissing">{{ t('database.state.passwordText') }}</p>
    <input
      ref="password"
      name="database-password"
      type="password"
      autocomplete="off"
      :aria-label="t('database.form.password')"
    />
    <label>
      <input v-model="remembers" type="checkbox" name="remember-password" />
      {{ t('database.form.remember') }}
    </label>
    <div class="actions">
      <button type="submit" class="primary" name="send-password">
        {{ t('database.form.connect') }}
      </button>
      <button type="button" name="edit-connection" @click="emit('edit')">
        {{ t('database.state.edit') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
form {
  display: grid;
  gap: 10px;
  width: min(420px, 100%);
  padding: 16px 14px;
}

h2 {
  font-size: 14px;
}

label,
.actions {
  display: flex;
  gap: 8px;
  align-items: center;
}
</style>

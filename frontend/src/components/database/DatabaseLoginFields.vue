<script setup lang="ts">
import { useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DatabaseFields } from '../../composables/database/useDatabaseForm'
import { useFormSecret } from '../../composables/secretentry/useFormSecret'
import DatabaseAgentFields from './DatabaseAgentFields.vue'

/** Who logs in, and to what. `fields` is edited in place. */
const props = defineProps<{ fields: DatabaseFields; hasPassword: boolean }>()

const { t } = useI18n()
const inputs = props.fields
const section = useTemplateRef<HTMLElement>('section')
const passwordInput = useTemplateRef<HTMLInputElement>('passwordInput')
useFormSecret(section, () => ({ id: 'database-password', name: inputs.name }))

/** The typed password stays in its field until it is sent. */
defineExpose({ password: () => passwordInput.value?.value ?? '' })
</script>

<template>
  <div ref="section" class="login">
    <label>
      <span>{{ t('database.form.user') }}</span>
      <input v-model="inputs.user" name="database-user" class="code" spellcheck="false" />
    </label>
    <label>
      <span>{{ t('database.form.password') }}</span>
      <input
        ref="passwordInput"
        name="database-password"
        type="password"
        autocomplete="off"
        :placeholder="hasPassword ? t('database.form.savedPassword') : ''"
      />
    </label>
  </div>
  <label>
    <span>{{ t('database.form.database') }}</span>
    <input
      v-model="inputs.database"
      name="database-chosen"
      class="code"
      spellcheck="false"
      :placeholder="t('database.form.databasePlaceholder')"
    />
    <small>{{ t('database.form.optional') }}</small>
  </label>
  <div class="checks">
    <label class="check">
      <input v-model="inputs.remembers" type="checkbox" name="remember-password" />
      <span>{{ t('database.form.remember') }}</span>
    </label>
    <label class="check">
      <input v-model="inputs.readOnly" type="checkbox" name="open-read-only" />
      <span>
        {{ t('database.form.readOnly') }}
        <small>{{ t('database.form.readOnlyHint') }}</small>
      </span>
    </label>
    <DatabaseAgentFields :fields="fields" />
  </div>
</template>

<style scoped>
.login {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

label:not(.check) {
  display: grid;
  gap: 6px;
  align-content: start;
  min-width: 0;
}

label:not(.check) > span {
  font-weight: 600;
}

small {
  color: var(--text-muted);
  font-size: inherit;
}

.checks {
  display: grid;
  gap: 10px;
}

.check {
  display: flex;
  gap: 10px;
  align-items: flex-start;
}

.check input {
  margin-top: 1px;
}

.check small {
  display: block;
}

.code {
  font-family: var(--font-terminal);
}

@media (max-width: 560px) {
  .login {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSavedPassword } from '../../composables/credentials/useSavedPassword'
import { useSecretEntry } from '../../composables/credentials/useSecretEntry'
import { useHostFormSection } from '../../composables/hosts/useHostForm'
import { useFailureText } from '../../composables/useFailureText'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import type { Host } from '../../types/hosts/host'

const props = defineProps<{ host: Host | null }>()

const { t } = useI18n()
const textOf = useFailureText()
const { saved, failure, load, save, forget } = useSavedPassword(
  injectRequired(credentialServiceKey),
)
// Read from the element on save so the password never becomes reactive state.
const section = useTemplateRef<HTMLElement>('section')
const passwordInput = useTemplateRef<HTMLInputElement>('passwordInput')

const labelText = computed(() =>
  t(saved.value ? 'credentials.section.replace' : 'credentials.section.password'),
)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

useSecretEntry(section, () => ({
  id: 'saved-password',
  name: props.host?.name ?? '',
}))
useHostFormSection().onSaved(async (host) => {
  const typed = passwordInput.value?.value
  if (typed) await save(host.id, typed)
})
onMounted(async () => {
  if (props.host) await load(props.host.id)
})

async function onForgetClick(): Promise<void> {
  if (props.host) await forget(props.host.id)
}
</script>

<template>
  <div ref="section" class="section">
    <label>
      {{ labelText }}
      <input ref="passwordInput" name="saved-password" type="password" autocomplete="off" />
    </label>
    <p>{{ t('credentials.section.hint') }}</p>
    <div v-if="saved" class="saved">
      <span role="status">{{ t('credentials.section.saved') }}</span>
      <button type="button" name="forget-password" @click="onForgetClick">
        {{ t('credentials.section.forget') }}
      </button>
    </div>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </div>
</template>

<style scoped>
.section,
label {
  display: grid;
  gap: 4px;
}

label,
p {
  color: var(--text-muted);
}

p {
  margin: 0;
}

input {
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
}

.saved {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
}

.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
}

button {
  padding: 2px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>

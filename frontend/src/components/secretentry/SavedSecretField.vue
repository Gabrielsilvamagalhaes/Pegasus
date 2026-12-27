<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { type SavedPasswordCalls, useSavedPassword } from '../../composables/credentials/useSavedPassword'
import { useHostFormSection } from '../../composables/hosts/useHostForm'
import { useFormSecret } from '../../composables/secretentry/useFormSecret'
import { useFailureText } from '../../composables/useFailureText'
import type { Host } from '../../types/hosts/host'

/**
 * The field of the host form for a secret that is kept in the keyring. `name` is
 * what the secret is called in the form, and `texts` the i18n key that has its
 * `password`, `replace`, `hint`, `saved` and `forget`.
 */
const props = defineProps<{
  host: Host | null
  service: SavedPasswordCalls
  name: string
  texts: string
}>()
defineSlots<{ default(): unknown }>()

const { t } = useI18n()
const textOf = useFailureText()
const { saved, failure, load, save, forget } = useSavedPassword(props.service)
// Read from the element on save so the password never becomes reactive state.
const section = useTemplateRef<HTMLElement>('section')
const passwordInput = useTemplateRef<HTMLInputElement>('passwordInput')

const labelText = computed(() => t(`${props.texts}.${saved.value ? 'replace' : 'password'}`))
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

useFormSecret(section, () => ({ id: `saved-${props.name}`, name: props.host?.name ?? '' }))
useHostFormSection().onSaved(async (host) => {
  const typed = passwordInput.value?.value
  if (typed) await save(host.id, typed)
  // Another login may have cost the host what was saved.
  else await load(host.id)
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
      <input ref="passwordInput" :name="`saved-${name}`" type="password" autocomplete="off" />
    </label>
    <p>{{ t(`${texts}.hint`) }}</p>
    <slot />
    <div v-if="saved" class="saved">
      <span role="status">{{ t(`${texts}.saved`) }}</span>
      <button type="button" :name="`forget-${name}`" @click="onForgetClick">
        {{ t(`${texts}.forget`) }}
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

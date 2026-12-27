<script setup lang="ts">
import { useTemplateRef } from 'vue'
import { useSecretPrompt } from '../../composables/secretentry/useSecretPrompt'
import type { SecretEntry } from '../../stores/credentials/useSecretEntryStore'

/**
 * The dialog of every secret the app asks for. The secret leaves it only
 * through `answer`, which resolves to whether it was accepted. It opens without
 * the focus unless `takesFocus` says that the user waits for exactly this one.
 */
const props = defineProps<{
  entry: SecretEntry
  label: string
  submitText: string
  cancelText: string
  answering: boolean
  answer: (secret: string) => Promise<boolean>
  dismiss: () => Promise<boolean>
  takesFocus?: () => boolean
}>()
defineSlots<{ default(): unknown; options(): unknown }>()

const form = useTemplateRef<HTMLFormElement>('form')
const input = useTemplateRef<HTMLInputElement>('input')
const { onSecretSubmit, onSecretInput, onDismissClick } = useSecretPrompt(
  { form, input },
  props.entry,
  {
    answer: (secret) => props.answer(secret),
    dismiss: () => props.dismiss(),
    takesFocus: () => props.takesFocus?.() ?? false,
  },
)
</script>

<template>
  <form
    ref="form"
    role="dialog"
    data-secret-layer
    @submit.prevent="answering || onSecretSubmit()"
  >
    <slot />
    <label class="secret">
      {{ label }}
      <input
        ref="input"
        name="credential"
        type="password"
        autocomplete="off"
        @input="onSecretInput"
      />
    </label>
    <slot name="options" />
    <div class="actions">
      <button type="submit" :disabled="answering">{{ submitText }}</button>
      <button type="button" name="dismiss-credential" :disabled="answering" @click="onDismissClick">
        {{ cancelText }}
      </button>
    </div>
  </form>
</template>

<style scoped>
form {
  display: grid;
  gap: 14px;
  width: min(420px, 100% - 32px);
  margin: 0 auto;
  padding-top: 12vh;
}

.secret {
  display: grid;
  gap: 4px;
  color: var(--text-muted);
}

.secret input {
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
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

button:disabled {
  opacity: 0.6;
}
</style>

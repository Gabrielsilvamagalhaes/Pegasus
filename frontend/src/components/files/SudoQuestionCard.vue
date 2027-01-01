<script setup lang="ts">
import { computed, onMounted, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CallHolder } from '../../composables/files/sudoCalls'
import type { TypedPassword } from '../../composables/files/useSudoAnswer'
import { useFormSecret } from '../../composables/secretentry/useFormSecret'

/**
 * Asks for the sudo password that a call waits for. `name` is the file or the folder, and
 * `canKeep` says that the password has a place in the keyring.
 */
const props = defineProps<{ holder: CallHolder; name: string; user: string; canKeep: boolean }>()
const emit = defineEmits<{ answer: [typed: TypedPassword]; cancel: [] }>()

const { t } = useI18n()
const form = useTemplateRef<HTMLFormElement>('form')
// Read from the element on submit, so the password never becomes reactive state.
const password = useTemplateRef<HTMLInputElement>('password')
const keeps = useTemplateRef<HTMLInputElement>('keeps')
const kind = computed(() => props.holder.question?.kind ?? 'save')
const { decide, undecide } = useFormSecret(form, () => ({
  id: 'files-sudo-password',
  name: props.name,
}))

function askAgain(): void {
  undecide()
  password.value?.focus()
}

function onPasswordSubmit(): void {
  const field = password.value
  // An empty answer would only ask sudo once more whether it wants a password.
  if (!field?.value || props.holder.isBusy) return
  const typed = { password: field.value, isKept: keeps.value?.checked ?? false }
  field.value = ''
  emit('answer', typed)
}

function onCancel(): void {
  decide(Promise.resolve(true))
  emit('cancel')
}

onMounted(() => {
  // The question comes a moment after the click, and the user may type elsewhere by then.
  const inUse = document.activeElement
  const isHere = inUse === document.body || !!form.value?.parentElement?.contains(inUse)
  if (isHere) password.value?.focus()
})
watch(() => props.holder.question, (question) => question && askAgain(), { flush: 'post' })
</script>

<template>
  <form
    ref="form"
    class="question"
    :aria-label="t(`files.sudo.${kind}.title`, { name })"
    @submit.prevent="onPasswordSubmit"
    @keydown.esc.stop.prevent="onCancel"
  >
    <h2>{{ t(`files.sudo.${kind}.title`, { name }) }}</h2>
    <p v-if="holder.question?.isRefused" class="failure" role="alert">
      {{ t(`files.sudo.${kind}.refused`) }}
    </p>
    <p v-else class="hint">{{ t('files.sudo.hint') }}</p>
    <label class="password">
      {{ t('files.sudo.password', { user }) }}
      <input
        ref="password"
        name="files-sudo-password"
        type="password"
        autocomplete="off"
      />
    </label>
    <label v-if="canKeep" class="keep">
      <input ref="keeps" type="checkbox" name="keep-sudo-password" />
      {{ t('files.sudo.keep') }}
    </label>
    <div class="actions">
      <button type="submit" class="primary" name="answer-sudo" :disabled="holder.isBusy">
        {{ t(`files.sudo.${kind}.${holder.isBusy ? 'busy' : 'submit'}`) }}
      </button>
      <button type="button" name="cancel-sudo" :disabled="holder.isBusy" @click="onCancel">
        {{ t('files.sudo.cancel') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.question {
  display: grid;
  flex: 0 1 auto;
  gap: 10px;
  min-height: 0;
  margin: 2px 14px 8px;
  padding: 14px 16px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
}

.hint,
.password {
  color: var(--text-muted);
}

.password {
  display: grid;
  gap: 6px;
  max-width: 340px;
  font-size: 12.5px;
}

.keep,
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
</style>

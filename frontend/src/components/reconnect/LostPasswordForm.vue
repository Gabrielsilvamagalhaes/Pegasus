<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFormSecret } from '../../composables/secretentry/useFormSecret'
import { useFailureText } from '../../composables/useFailureText'
import { useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import type { SessionTab } from '../../types/tabs/tab'

/**
 * Asks for the password or the passphrase that is not saved. It appears by itself, so it
 * never takes the focus: the user may be typing elsewhere.
 */
const props = defineProps<{ tab: SessionTab }>()
const emit = defineEmits<{ send: [secret: string]; dismiss: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const store = useLostTabStore()
const input = useTemplateRef<HTMLInputElement>('input')
const host = computed(() => props.tab.label || props.tab.address)
const field = useTemplateRef<HTMLElement>('field')
// Only the field: a click on a button beside it is the user's decision.
useFormSecret(field, () => ({ id: `lost-password-${props.tab.tabId}`, name: host.value }))
const lost = computed(() => store.lost[props.tab.tabId])
const kind = computed(() => (lost.value?.secretKind === 'passphrase' ? 'passphrase' : 'password'))
const failureText = computed(() => (lost.value?.failure ? textOf(lost.value.failure) : ''))

// What was typed goes from the field to the service, and is never state.
function onSecretSubmit(): void {
  const typed = input.value
  // An empty one would spend a try on the server.
  if (!typed?.value || lost.value?.isSending) return
  const secret = typed.value
  typed.value = ''
  emit('send', secret)
}
</script>

<template>
  <form :aria-label="t('reconnect.password.name', { host })" @submit.prevent="onSecretSubmit">
    <div class="news">
      <strong role="status">{{ t('reconnect.password.title', { host }) }}</strong>
      <span v-if="failureText" class="failure" role="alert">{{ failureText }}</span>
      <span v-else class="text">{{ t(`reconnect.password.${kind}.text`) }}</span>
    </div>
    <label ref="field">
      <span>{{ t(`reconnect.password.${kind}.label`, { user: tab.user }) }}</span>
      <input ref="input" name="lost-password" type="password" autocomplete="off" />
    </label>
    <div class="actions">
      <button type="button" class="small" name="not-now" @click="emit('dismiss')">
        {{ t('reconnect.password.notNow') }}
      </button>
      <button type="submit" class="small primary" :disabled="lost?.isSending">
        {{ t(lost?.isSending ? 'reconnect.password.sending' : 'reconnect.password.submit') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
form {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 10px 14px;
  align-items: end;
  padding: 12px 14px;
  border-top: 1px solid var(--border);
  background: var(--surface-raised);
}

.news {
  display: grid;
  flex: 1 1 260px;
  gap: 2px;
  min-width: 0;
}

strong {
  font: 600 14px / 1.45 var(--font-ui);
  overflow-wrap: anywhere;
}

.text,
label {
  color: var(--text-muted);
}

label {
  display: grid;
  flex: 1 1 200px;
  gap: 4px;
}

.actions {
  display: flex;
  gap: 8px;
}
</style>

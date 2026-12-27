<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'

defineProps<{ name: string }>()

const { t } = useI18n()
const store = useCredentialStore()
const entries = useSecretEntryStore()

function onContinueClick(): void {
  store.focusCurrent()
  entries.acknowledge()
}
</script>

<template>
  <div class="interrupted" role="alert">
    <h1>{{ t('credentials.interrupted.title', { name }) }}</h1>
    <p>{{ t('credentials.interrupted.message') }}</p>
    <p v-if="store.current">
      {{ t('credentials.interrupted.next', { name: store.current.label }) }}
    </p>
    <!--
      Never focused, and deaf to Enter: the user may still be typing a password,
      whose last keys are Tab and Enter. A click or the space bar is a decision.
    -->
    <button
      type="button"
      name="acknowledge-interruption"
      @keydown.enter.prevent
      @click="onContinueClick"
    >
      {{ t('credentials.interrupted.continue') }}
    </button>
  </div>
</template>

<style scoped>
.interrupted {
  display: grid;
  gap: 14px;
  justify-items: start;
  width: min(420px, 100% - 32px);
  margin: 0 auto;
  padding-top: 12vh;
}

h1,
p {
  margin: 0;
  overflow-wrap: anywhere;
}

h1 {
  font-size: 20px;
}

button {
  padding: 8px 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useStrayInputGuard } from '../../composables/hostkey/useStrayInputGuard'

defineProps<{ name: string }>()

const { t } = useI18n()
// A click meant for the dialog that was here must not dismiss this.
const ready = useStrayInputGuard()
</script>

<template>
  <div class="interrupted" role="alert" data-secret-layer>
    <h1>{{ t('credentials.interrupted.title', { name }) }}</h1>
    <p>{{ t('credentials.interrupted.message') }}</p>
    <!-- No handler: useSecretKeyboardGuard hears the click of any control. -->
    <button type="button" name="acknowledge-interruption" :disabled="!ready">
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

button:disabled {
  opacity: 0.6;
}
</style>

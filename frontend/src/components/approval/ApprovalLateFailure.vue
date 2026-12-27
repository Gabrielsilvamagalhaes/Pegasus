<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'

defineProps<{ failure: CallFailure }>()
const emit = defineEmits<{ dismiss: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
</script>

<template>
  <section class="late-failure">
    <p role="alert">
      <strong>{{ t('approval.late.title') }}</strong> {{ textOf(failure) }}
    </p>
    <button type="button" name="dismiss-late-failure" @click="emit('dismiss')">
      {{ t('approval.late.dismiss') }}
    </button>
  </section>
</template>

<style scoped>
/* Under the banner that says who controls the terminal, far from the prompt. */
.late-failure {
  position: absolute;
  top: 64px;
  right: 0;
  left: 0;
  display: flex;
  gap: 12px;
  align-items: center;
  padding: 8px 12px;
  border-bottom: 1px solid var(--danger);
  background: var(--surface-raised);
}

p {
  flex: 1;
  margin: 0;
  overflow-wrap: anywhere;
}

button {
  flex: none;
  padding: 5px 12px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>

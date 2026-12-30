<script setup lang="ts">
import { useI18n } from 'vue-i18n'

/** Says that the agents wrote to each other for long, and lets the user go on with it. */
const emit = defineEmits<{ goOn: [] }>()

const { t } = useI18n()
</script>

<template>
  <section>
    <p role="status">{{ t('chatagents.pause.text') }}</p>
    <button type="button" name="let-agents-go-on" @click="emit('goOn')">
      {{ t('chatagents.pause.goOn') }}
    </button>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 8px;
  justify-items: start;
  padding: 10px;
  border: 1px solid var(--border);
  border-radius: 9px;
}

p {
  line-height: 1.5;
}

button {
  min-height: 30px;
}
</style>

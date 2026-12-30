<script setup lang="ts">
import { useI18n } from 'vue-i18n'

/** The words of a dictated message to look at before it is sent. A press selects one. */
defineProps<{ words: readonly string[] }>()
const emit = defineEmits<{ select: [word: string] }>()

const { t } = useI18n()
</script>

<template>
  <div class="words">
    <span>{{ t('dictation.check') }}</span>
    <button
      v-for="word in words"
      :key="word"
      type="button"
      name="dictated-word"
      :aria-label="t('dictation.select', { word })"
      @click="emit('select', word)"
    >
      {{ word }}
    </button>
  </div>
</template>

<style scoped>
.words {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  padding: 4px 12px 6px;
}

span {
  color: var(--text-muted);
  font-size: 12px;
}

button {
  max-width: 100%;
  min-height: 24px;
  padding: 0 8px;
  overflow: hidden;
  border-radius: 6px;
  background: var(--surface);
  font: 400 12px / 1.4 var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

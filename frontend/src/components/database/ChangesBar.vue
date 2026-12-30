<script setup lang="ts">
import { useI18n } from 'vue-i18n'

/** Says how many changes wait to be applied, and what to do with them. */
defineProps<{ count: number; canApply: boolean }>()
const emit = defineEmits<{ discard: []; review: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="bar">
    <strong role="status">{{ t('database.changes.waiting', count) }}</strong>
    <button type="button" name="discard-changes" @click="emit('discard')">
      {{ t('database.changes.discard') }}
    </button>
    <button
      type="button"
      class="primary"
      name="review-changes"
      :disabled="!canApply"
      @click="emit('review')"
    >
      {{ t('database.changes.review') }}
    </button>
  </div>
</template>

<style scoped>
.bar {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  padding: 8px 10px 8px 14px;
  border-top: 1px solid var(--border);
}

strong {
  flex: 1 1 200px;
  font-weight: 600;
}

button {
  min-height: 32px;
  padding: 0 12px;
}
</style>

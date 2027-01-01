<script setup lang="ts">
import { useI18n } from 'vue-i18n'

/** Why there are no files to show, and the way on. */
defineProps<{ place: 'none' | 'connecting' | 'ended' | 'waiting'; host: string }>()
const emit = defineEmits<{ showSessions: [] }>()

const { t } = useI18n()
</script>

<template>
  <section class="place">
    <h2>{{ t(`files.place.${place}.title`, { host }) }}</h2>
    <p>{{ t(`files.place.${place}.text`) }}</p>
    <button type="button" class="small" name="show-sessions-list" @click="emit('showSessions')">
      {{ t('files.place.showSessions') }}
    </button>
  </section>
</template>

<style scoped>
.place {
  display: grid;
  flex: 1;
  gap: 8px;
  align-content: start;
  justify-items: start;
  padding: 8px 12px;
}

h2 {
  font-size: 13px;
}

p {
  color: var(--text-muted);
}

button {
  margin-top: 4px;
}
</style>

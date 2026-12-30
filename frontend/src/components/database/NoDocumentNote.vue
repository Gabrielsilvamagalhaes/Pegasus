<script setup lang="ts">
import { useI18n } from 'vue-i18n'

/** What to do in an open connection with nothing open in it. */
defineProps<{ user: string; hasDatabases: boolean }>()
const emit = defineEmits<{ query: []; edit: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="nothing">
    <template v-if="hasDatabases">
      <p>{{ t('database.documents.empty') }}</p>
      <button type="button" name="first-query" @click="emit('query')">
        {{ t('database.documents.addQuery') }}
      </button>
    </template>
    <template v-else>
      <h2>{{ t('database.state.noDatabase') }}</h2>
      <p>{{ t('database.state.noDatabaseText', { user }) }}</p>
      <button type="button" name="edit-connection" @click="emit('edit')">
        {{ t('database.state.edit') }}
      </button>
    </template>
  </div>
</template>

<style scoped>
.nothing {
  display: grid;
  flex: 1 1 0;
  gap: 12px;
  place-content: center;
  justify-items: center;
  min-height: 0;
  padding: 14px;
  text-align: center;
}

h2 {
  font-size: 14px;
}

p {
  max-width: 48ch;
  color: var(--text-muted);
}
</style>

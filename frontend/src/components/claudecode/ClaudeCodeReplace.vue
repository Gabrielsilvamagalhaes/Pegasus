<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{ found: string; relay: string }>()
const emit = defineEmits<{ confirm: [seen: string]; cancel: [] }>()

const { t } = useI18n()
</script>

<template>
  <fieldset>
    <p>{{ t('claudecode.confirmReplace', { command: found, relay }) }}</p>
    <button type="button" name="claude-code-confirm" @click="emit('confirm', found)">
      {{ t('claudecode.confirm') }}
    </button>
    <button type="button" name="claude-code-cancel" @click="emit('cancel')">
      {{ t('claudecode.cancel') }}
    </button>
  </fieldset>
</template>

<style scoped>
fieldset {
  margin: 0;
  padding: 0;
  border: 0;
}

p {
  margin: 0 0 8px;
  overflow-wrap: anywhere;
}

button {
  margin-right: 8px;
}
</style>

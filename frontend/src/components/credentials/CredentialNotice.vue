<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'

const { t } = useI18n()
const textOf = useFailureText()
const store = useCredentialStore()

const noticeText = computed(() => {
  if (!store.notSaved) return ''
  const { label, kind, failure } = store.notSaved
  return t(`credentials.kind.${kind}.notSaved`, { name: label, reason: textOf(failure) })
})
</script>

<template>
  <div v-if="noticeText" class="notice" role="alert">
    <span>{{ noticeText }}</span>
    <button type="button" name="dismiss-notice" @click="store.reportNotSaved(null)">
      {{ t('credentials.notSaved.dismiss') }}
    </button>
  </div>
</template>

<style scoped>
.notice {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
  padding: 6px 10px;
  border-bottom: 1px solid var(--border);
  color: var(--danger);
  overflow-wrap: anywhere;
}

button {
  padding: 2px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
  color: var(--text);
}
</style>

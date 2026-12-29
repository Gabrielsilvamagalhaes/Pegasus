<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import type { CallFailure } from '../../services/callFailure'

/** Says why no file of the server can be shown. */
const props = defineProps<{ host: string; failure: CallFailure }>()
const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
const textOf = useFilesFailureText()
const isWithoutSftp = computed(() => props.failure.code === 'files.no_sftp')
</script>

<template>
  <div class="unavailable" role="status">
    <template v-if="isWithoutSftp">
      <h2>{{ t('files.place.noSftp.title', { host }) }}</h2>
      <p>{{ t('files.place.noSftp.text') }}</p>
    </template>
    <template v-else>
      <h2>{{ t('files.place.failed.title', { host }) }}</h2>
      <p>{{ textOf(failure) }}</p>
    </template>
    <button type="button" class="small" name="retry-files" @click="emit('retry')">
      {{ t('files.place.retry') }}
    </button>
  </div>
</template>

<style scoped>
.unavailable {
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

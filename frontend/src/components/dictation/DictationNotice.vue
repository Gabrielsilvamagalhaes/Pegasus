<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'

/** Says below the field why there is no text, or how long a slow computer still takes. */
defineProps<{
  /** Empty while the text is being written. */
  failureText: string
  waitText: string
}>()
const emit = defineEmits<{ cancel: []; again: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="notice">
    <template v-if="failureText">
      <WindowIcon name="warning" :size="18" class="sign" />
      <span class="text" role="alert">{{ failureText }}</span>
      <button type="button" class="small" name="cancel-dictation" @click="emit('cancel')">
        {{ t('dictation.close') }}
      </button>
      <button type="button" class="small primary" name="retry-dictation" @click="emit('again')">
        {{ t('dictation.again') }}
      </button>
    </template>
    <template v-else>
      <span class="text">{{ t('dictation.writing') }}. {{ waitText }}</span>
      <button type="button" class="small" name="cancel-dictation" @click="emit('cancel')">
        {{ t('dictation.cancel') }}
      </button>
    </template>
  </div>
</template>

<style scoped>
.notice {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  padding: 4px 12px 6px;
}

.text {
  flex: 1 1 160px;
  min-width: 0;
}

.sign {
  color: var(--agent);
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'

/** Opens the dialog that attaches files to the message. */
const { t } = useI18n()
</script>

<template>
  <button
    type="button"
    class="attach"
    name="attach-files"
    :aria-label="t('attachments.attach')"
    :title="t('attachments.attach')"
  >
    <WindowIcon name="clip" :size="18" />
  </button>
</template>

<style scoped>
.attach {
  width: 30px;
  min-height: 30px;
  padding: 0;
  border-color: transparent;
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks before a theme of the user is gone. */
defineProps<{ name: string }>()
const emit = defineEmits<{ confirm: [] }>()
const isOpen = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="t('themes.remove.title', { name })">
    <p>{{ t('themes.remove.note') }}</p>
    <div class="actions">
      <button type="button" name="keep-theme" @click="isOpen = false">
        {{ t('themes.remove.keep') }}
      </button>
      <button type="button" class="danger" name="confirm-delete-theme" @click="emit('confirm')">
        {{ t('themes.remove.confirm') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>

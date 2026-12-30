<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import WindowDialog from '../window/WindowDialog.vue'

/** Deletes a saved connection, once the user confirmed it. */
defineProps<{ name: string; disabled: boolean }>()
const emit = defineEmits<{ confirm: [] }>()

const { t } = useI18n()
const isAsking = ref(false)

function onConfirmClick(): void {
  isAsking.value = false
  emit('confirm')
}
</script>

<template>
  <button
    type="button"
    class="danger remove"
    name="delete-database"
    :disabled="disabled"
    @click="isAsking = true"
  >
    {{ t('database.form.delete') }}
  </button>
  <WindowDialog v-model:open="isAsking" :title="t('database.form.deleteTitle', { name })">
    <p>{{ t('database.form.deleteText') }}</p>
    <div class="actions">
      <button type="button" name="keep-database" @click="isAsking = false">
        {{ t('database.form.keep') }}
      </button>
      <button type="button" class="danger" name="confirm-delete-database" @click="onConfirmClick">
        {{ t('database.form.delete') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.remove {
  margin-left: auto;
}

.actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}
</style>

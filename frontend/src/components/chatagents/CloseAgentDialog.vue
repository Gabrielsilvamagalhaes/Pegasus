<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import DialogBody from '../window/DialogBody.vue'

/** Asks before an agent is closed in the middle of its work. */
defineProps<{ name: string }>()
const emit = defineEmits<{ keep: []; confirm: [] }>()

const { t } = useI18n()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
onMounted(() => dialog.value?.showModal())
</script>

<template>
  <dialog ref="dialog" data-glass="over" aria-labelledby="close-agent-title" @close="emit('keep')">
    <DialogBody>
      <h2 id="close-agent-title">{{ t('chatagents.closing.title', { name }) }}</h2>
      <p>{{ t('chatagents.closing.text') }}</p>
      <div class="actions">
        <button type="button" name="keep-agent" autofocus @click="emit('keep')">
          {{ t('chatagents.closing.keep') }}
        </button>
        <button type="button" class="primary" name="confirm-close-agent" @click="emit('confirm')">
          {{ t('chatagents.closing.confirm') }}
        </button>
      </div>
    </DialogBody>
  </dialog>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>

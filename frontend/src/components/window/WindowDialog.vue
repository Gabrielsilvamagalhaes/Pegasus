<script setup lang="ts">
import { onMounted, useId, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'
import DialogBody from './DialogBody.vue'

/**
 * A modal dialog with a title and a way out. Its content is there while it is closed,
 * so what it follows goes on. Only a gesture of the user may open it.
 */
defineProps<{ title: string }>()
defineSlots<{ default(): unknown }>()
const isOpen = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const titleId = useId()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')

function follow(open: boolean): void {
  if (open && !dialog.value?.open) dialog.value?.showModal()
  if (!open && dialog.value?.open) dialog.value.close()
}
watch(isOpen, follow, { flush: 'post' })
onMounted(() => follow(isOpen.value))
</script>

<template>
  <dialog ref="dialog" data-glass="over" :aria-labelledby="titleId" @close="isOpen = false">
    <DialogBody>
      <div class="heading">
        <h2 :id="titleId">{{ title }}</h2>
        <button
          type="button"
          class="icon"
          name="close-dialog"
          :aria-label="t('window.closeDialog')"
          @click="isOpen = false"
        >
          <WindowIcon name="close" />
        </button>
      </div>
      <slot />
    </DialogBody>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(560px, 100% - 32px);
}

.heading {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
}
</style>

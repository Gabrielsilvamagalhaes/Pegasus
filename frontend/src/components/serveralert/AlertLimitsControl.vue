<script setup lang="ts">
import { onScopeDispose, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ServerLimitsEditing } from '../../composables/serveralert/useServerLimits'
import WindowIcon from '../icons/WindowIcon.vue'
import AlertLimitsPanel from './AlertLimitsPanel.vue'

/** The button that shows the limits of a server under itself. */
defineProps<{ name: string; editing: ServerLimitsEditing }>()

const { t } = useI18n()
const isOpen = ref(false)
const control = useTemplateRef<HTMLElement>('control')
const toggle = useTemplateRef<HTMLButtonElement>('toggle')

function close(): void {
  isOpen.value = false
  toggle.value?.focus()
}

/** A click rather than the press before it: that one saves the number being typed. */
function onDocumentClick({ target }: MouseEvent): void {
  if (!(target instanceof Node && control.value?.contains(target))) isOpen.value = false
}

document.addEventListener('click', onDocumentClick)
onScopeDispose(() => document.removeEventListener('click', onDocumentClick))
</script>

<template>
  <div ref="control" class="control">
    <button
      ref="toggle"
      type="button"
      class="toggle"
      name="alert-limits"
      aria-haspopup="dialog"
      :aria-expanded="isOpen"
      @click="isOpen = !isOpen"
    >
      <WindowIcon name="bell" :size="16" />
      {{ t('serveralert.button') }}
    </button>
    <AlertLimitsPanel v-if="isOpen" :name="name" :editing="editing" @close="close" />
  </div>
</template>

<style scoped>
.control {
  /* At the right also where the heading breaks in two rows: the limits open to the left. */
  margin-left: auto;
  position: relative;
}

.toggle {
  gap: 7px;
  min-height: 32px;
  padding: 0 13px;
}
</style>

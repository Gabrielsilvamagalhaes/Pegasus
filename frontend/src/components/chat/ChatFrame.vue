<script setup lang="ts">
import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { chatWidthStorageKey } from '../../services/window/chatWidthStorage'
import { chatWidths, useChatPanelStore } from '../../stores/window/useChatPanelStore'
import SideFrame from '../window/SideFrame.vue'

/** The place of the chat beside the terminal, as wide as the user wants it. */
defineSlots<{ default(): unknown }>()

const { t } = useI18n()
const chat = useChatPanelStore()
const storage = inject(chatWidthStorageKey, null)
</script>

<template>
  <SideFrame
    :title="t('chat.title')"
    :width-label="t('chat.width')"
    :panel="chat"
    :widths="chatWidths"
    :storage="storage"
    data-file-drop-target
  >
    <slot />
  </SideFrame>
</template>

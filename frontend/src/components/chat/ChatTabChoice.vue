<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatPlaceOption } from '../../composables/chat/useChatPlace'
import type { ChatPlaceChoice } from '../../stores/chat/useChatStore'
import ChatChipMenu from './ChatChipMenu.vue'
import ChatTabOption from './ChatTabOption.vue'

/** The tab the agent works in, and a menu to choose another. */
const props = defineProps<{
  options: readonly ChatPlaceOption[]
  current: ChatPlaceOption | null
}>()
const choice = defineModel<ChatPlaceChoice>({ required: true })

const { t } = useI18n()
const chosenId = computed(() => (typeof choice.value === 'object' ? choice.value.tabId : ''))
const name = computed(
  () => props.current?.name ?? t(choice.value === 'gone' ? 'chat.place.gone' : 'chat.place.none'),
)

function onPlacePick(picked: ChatPlaceChoice, close: () => void): void {
  choice.value = picked
  close()
}
</script>

<template>
  <ChatChipMenu
    v-slot="{ close }"
    name="chat-tab"
    icon="promptLine"
    :text="name"
    :label="t('chat.place.label', { name })"
    :menu-label="t('chat.place.menu')"
  >
    <ChatTabOption
      :title="t('chat.place.front')"
      :checked="choice === 'front'"
      @pick="onPlacePick('front', close)"
    />
    <ChatTabOption
      v-for="option in options"
      :key="option.tabId"
      :title="option.name"
      :detail="option.directory"
      :obstacle="option.obstacle"
      :checked="chosenId === option.tabId"
      @pick="onPlacePick({ tabId: option.tabId }, close)"
    />
    <ChatTabOption
      :title="t('chat.place.none')"
      :checked="choice === 'none'"
      @pick="onPlacePick('none', close)"
    />
  </ChatChipMenu>
</template>

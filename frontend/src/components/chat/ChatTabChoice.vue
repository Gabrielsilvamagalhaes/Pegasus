<script setup lang="ts">
import { computed, nextTick, ref, useId, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatPlaceOption } from '../../composables/chat/useChatPlace'
import { useMenuKeys } from '../../composables/chat/useMenuKeys'
import type { ChatPlaceChoice } from '../../stores/chat/useChatStore'
import WindowIcon from '../icons/WindowIcon.vue'
import ChatTabOption from './ChatTabOption.vue'

/** The tab the agent works in, and a menu to choose another. */
defineProps<{ options: readonly ChatPlaceOption[]; current: ChatPlaceOption | null }>()
const choice = defineModel<ChatPlaceChoice>({ required: true })

const { t } = useI18n()
const menuId = useId()
const isOpen = ref(false)
const chip = useTemplateRef<HTMLButtonElement>('chip')
const root = useTemplateRef<HTMLElement>('root')
const menu = useTemplateRef<HTMLElement>('menu')
const onMenuKeydown = useMenuKeys(menu)
const chosenId = computed(() => (typeof choice.value === 'object' ? choice.value.tabId : ''))

async function onChipClick(): Promise<void> {
  isOpen.value = !isOpen.value
  await nextTick()
  menu.value?.querySelector<HTMLElement>('[aria-checked=true]')?.focus()
}
function close(): void {
  isOpen.value = false
  chip.value?.focus()
}
function onPlacePick(picked: ChatPlaceChoice): void {
  choice.value = picked
  close()
}
function onFocusout({ relatedTarget }: FocusEvent): void {
  if (!(relatedTarget instanceof Node && root.value?.contains(relatedTarget))) isOpen.value = false
}
</script>

<template>
  <!-- biome-ignore lint/a11y/noStaticElementInteractions: the events are those of the buttons in it -->
  <div ref="root" class="place" @focusout="onFocusout" @keydown.esc="isOpen && close()">
    <button
      ref="chip"
      type="button"
      class="chip quiet"
      name="chat-tab"
      aria-haspopup="menu"
      :aria-expanded="isOpen"
      :aria-controls="menuId"
      :aria-label="t('chat.place.label', { name: current?.name ?? t('chat.place.none') })"
      @click="onChipClick"
    >
      <WindowIcon name="promptLine" :size="14" />
      <span>{{ current?.name ?? t('chat.place.none') }}</span>
      <WindowIcon name="chevronDown" :size="12" />
    </button>
    <div
      v-if="isOpen"
      :id="menuId"
      ref="menu"
      class="menu"
      role="menu"
      :aria-label="t('chat.place.menu')"
      @keydown="onMenuKeydown"
    >
      <ChatTabOption
        :title="t('chat.place.front')"
        :checked="choice === 'front'"
        @pick="onPlacePick('front')"
      />
      <ChatTabOption
        v-for="option in options"
        :key="option.tabId"
        :title="option.name"
        :detail="option.directory"
        :obstacle="option.obstacle"
        :checked="chosenId === option.tabId"
        @pick="onPlacePick({ tabId: option.tabId })"
      />
      <ChatTabOption
        :title="t('chat.place.none')"
        :checked="choice === 'none'"
        @pick="onPlacePick('none')"
      />
    </div>
  </div>
</template>

<style scoped>
.place {
  flex: 1;
  min-width: 0;
}

.chip {
  gap: 6px;
  max-width: 100%;
  min-height: 28px;
  padding: 0 8px;
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
}

.chip span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Over the whole composer, which has a frame to stand on. */
.menu {
  position: absolute;
  z-index: 2;
  right: 0;
  bottom: calc(100% + 6px);
  left: 0;
  display: grid;
  gap: 2px;
  max-height: 260px;
  padding: 6px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-raised);
  box-shadow: 0 8px 24px rgb(18 22 31 / 60%);
}
</style>

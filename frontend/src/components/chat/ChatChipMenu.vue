<script setup lang="ts">
import { nextTick, ref, useId, useTemplateRef } from 'vue'
import { useMenuKeys } from '../../composables/chat/useMenuKeys'
import GlassPlate from '../glass/GlassPlate.vue'
import type { IconName } from '../icons/iconShapes'
import WindowIcon from '../icons/WindowIcon.vue'

/**
 * A chip under the field of the chat that shows what is chosen, and opens a menu over the
 * composer to choose something else. The options are `menuitemradio` buttons.
 */
defineProps<{ name: string; text: string; label: string; menuLabel: string; icon?: IconName }>()
defineSlots<{ default(props: { close: () => void }): unknown }>()

const menuId = useId()
const isOpen = ref(false)
const chip = useTemplateRef<HTMLButtonElement>('chip')
const root = useTemplateRef<HTMLElement>('root')
const menu = useTemplateRef<HTMLElement>('menu')
const onMenuKeydown = useMenuKeys(menu)

async function onChipClick(): Promise<void> {
  isOpen.value = !isOpen.value
  await nextTick()
  menu.value?.querySelector<HTMLElement>('[aria-checked=true]')?.focus()
}
function close(): void {
  isOpen.value = false
  chip.value?.focus()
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
      :name="name"
      aria-haspopup="menu"
      :aria-expanded="isOpen"
      :aria-controls="menuId"
      :aria-label="label"
      @click="onChipClick"
    >
      <WindowIcon v-if="icon" :name="icon" :size="14" />
      <span>{{ text }}</span>
      <WindowIcon name="chevronDown" :size="12" />
    </button>
    <div v-if="isOpen" class="menu" data-glass="over">
      <GlassPlate />
      <div
        :id="menuId"
        ref="menu"
        class="options"
        role="menu"
        :aria-label="menuLabel"
        data-glass-rows="[role=menuitemradio]"
        @keydown="onMenuKeydown"
      >
        <slot :close="close" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.place {
  min-width: 0;
}

.chip {
  gap: 6px;
  max-width: 100%;
  min-height: 28px;
  padding: 0 8px;
  color: var(--chip-color, var(--text-muted));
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
  padding: 6px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-raised);
  box-shadow: 0 8px 24px rgb(18 22 31 / 60%);
}

/* It scrolls and not the menu, which would cut off its glass. */
.options {
  display: grid;
  gap: 2px;
  max-height: 246px;
  overflow-y: auto;
}

.options :deep(button:focus-visible) {
  outline-offset: -2px;
}
</style>

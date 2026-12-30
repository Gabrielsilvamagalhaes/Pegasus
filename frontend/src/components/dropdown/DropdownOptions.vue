<script setup lang="ts">
import { onMounted, ref, useTemplateRef, watch } from 'vue'
import { type OptionsPlace, placeOptions } from '../../composables/dropdown/placeOptions'
import { useLostPlace } from '../../composables/dropdown/useLostPlace'
import type { DropdownOption, DropdownValue } from '../../types/dropdown/dropdownOption'
import GlassPlate from '../glass/GlassPlate.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** The open list of DropdownField.vue, which keeps the focus and names the current option. */
const props = defineProps<{
  id: string
  /** The field, which the list stands under or over. */
  anchor: HTMLElement
  label: string
  options: readonly DropdownOption[]
  value: DropdownValue
  current: number
  isPointed: boolean
}>()
const emit = defineEmits<{ point: [index: number]; choose: [index: number]; lost: [] }>()

const menu = useTemplateRef<HTMLElement>('menu')
const list = useTemplateRef<HTMLElement>('list')
const field = props.anchor.getBoundingClientRect()
const place = ref<OptionsPlace>({ left: field.left, top: field.bottom, maxHeight: 0 })
const isPlaced = ref(false)

function showCurrent(): void {
  // Under the pointer it is in view, and a line cut in half must not move away from it.
  if (props.isPointed) return
  list.value?.children[props.current]?.scrollIntoView?.({ block: 'nearest' })
}

onMounted(() => {
  const { offsetWidth: width = 0, offsetHeight: height = 0 } = menu.value ?? {}
  const { innerWidth, innerHeight } = window
  place.value = placeOptions({
    field,
    list: { width, height },
    window: { width: innerWidth, height: innerHeight },
  })
  isPlaced.value = true
})
watch([() => props.current, isPlaced], showCurrent, { flush: 'post' })
useLostPlace(props.anchor, () => emit('lost'))
</script>

<template>
  <!-- A press in it must not take the focus from the field, which would close it. -->
  <!-- biome-ignore lint/a11y/noStaticElementInteractions: the options are in the list in it -->
  <div
    ref="menu"
    class="menu"
    :style="{
      left: `${place.left}px`,
      top: `${place.top}px`,
      minWidth: `${field.width}px`,
      maxHeight: isPlaced ? `${place.maxHeight}px` : undefined,
    }"
    data-glass="over"
    @mousedown.prevent
  >
    <GlassPlate />
    <div
      :id="id"
      ref="list"
      class="options"
      :class="{ pointed: isPointed }"
      role="listbox"
      :aria-label="label"
      data-glass-rows="[role=option]"
    >
      <!-- biome-ignore lint/a11y/useKeyWithClickEvents: the field takes the keys -->
      <div
        v-for="(option, index) in options"
        :id="`${id}-${index}`"
        :key="option.value"
        class="option"
        :class="{ current: index === current }"
        role="option"
        tabindex="-1"
        :data-value="option.value"
        :aria-selected="option.value === value"
        @pointermove="emit('point', index)"
        @click="emit('choose', index)"
      >
        <span>{{ option.text }}</span>
        <WindowIcon v-if="option.value === value" name="done" :size="15" />
      </div>
    </div>
  </div>
</template>

<style scoped>
/* Over everything but a dialog, as PlacedMenu.vue is. */
.menu {
  position: fixed;
  z-index: 61;
  display: flex;
  flex-direction: column;
  max-width: calc(100vw - 16px);
  padding: 4px;
  border: 1px solid var(--field-border);
  border-radius: 10px;
  background: var(--surface);
  box-shadow: 0 8px 24px rgb(18 22 31 / 45%);
}

/*
 * It scrolls and not the menu, which would cut off its glass. Eight lines and a half: what
 * is cut says that there is more.
 */
.options {
  display: grid;
  gap: 1px;
  min-height: 0;
  max-height: 280px;
  overflow-y: auto;
  overscroll-behavior: contain;
}

.option {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  min-width: 0;
  min-height: 32px;
  padding: 0 8px 0 10px;
  border-radius: 7px;
  cursor: default;
}

.option.current {
  background: var(--surface-selected);
}

.option[aria-selected="true"] {
  font-weight: 600;
}

/* A long name makes the list wider than its field, up to a point. */
span {
  max-width: max(320px, 100%);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

svg {
  flex: none;
  color: var(--you);
}
</style>

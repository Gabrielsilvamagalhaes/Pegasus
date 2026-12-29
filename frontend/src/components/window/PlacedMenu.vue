<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue'

/** One action of a menu. */
export interface PlacedMenuItem {
  name: string
  text: string
  /** Shows as something that deletes. */
  isDangerous?: boolean
  /** Has a line above it, which sets it apart from the items before. */
  startsGroup?: boolean
  run(): void
}

/** A menu at a point of the window, kept inside it. A click beside it closes it. */
const props = defineProps<{
  x: number
  y: number
  label: string
  closeLabel: string
  /** The name of the button beside the menu, which closes it. */
  closeName: string
  items: readonly PlacedMenuItem[]
}>()
const emit = defineEmits<{ close: [] }>()

const menu = useTemplateRef<HTMLElement>('menu')
const place = ref({ left: props.x, top: props.y })
const before = document.activeElement

onMounted(() => {
  const { offsetWidth = 0, offsetHeight = 0 } = menu.value ?? {}
  const least = 8
  place.value = {
    left: Math.max(least, Math.min(props.x, window.innerWidth - offsetWidth - least)),
    top: Math.max(least, Math.min(props.y, window.innerHeight - offsetHeight - least)),
  }
  focusItem(0)
})

function buttons(): HTMLElement[] {
  return [...(menu.value?.querySelectorAll<HTMLElement>('[role=menuitem]') ?? [])]
}

function focusItem(index: number): void {
  const all = buttons()
  all[(index + all.length) % all.length]?.focus()
}

/** The keys go back to where they were, unless what the item opens takes them next. */
function close(): void {
  if (before instanceof HTMLElement) before.focus()
  emit('close')
}

function onItemClick(run: () => void): void {
  close()
  run()
}

const steps: Partial<Record<string, (index: number) => number>> = {
  ArrowDown: (index) => index + 1,
  ArrowUp: (index) => index - 1,
  Home: () => 0,
  End: () => -1,
}

function onMenuKey(event: KeyboardEvent): void {
  const step = steps[event.key]
  if (!step && event.key !== 'Escape' && event.key !== 'Tab') return
  event.preventDefault()
  event.stopPropagation()
  if (step) focusItem(step(buttons().indexOf(document.activeElement as HTMLElement)))
  else close()
}
</script>

<template>
  <button
    type="button"
    class="beside"
    :name="closeName"
    tabindex="-1"
    :aria-label="closeLabel"
    @click="close"
    @contextmenu.prevent="close"
  />
  <div
    ref="menu"
    class="menu"
    role="menu"
    tabindex="-1"
    :aria-label="label"
    :style="{ left: `${place.left}px`, top: `${place.top}px` }"
    @keydown="onMenuKey"
  >
    <template v-for="{ name, text, isDangerous, startsGroup, run } in items" :key="name">
      <hr v-if="startsGroup">
      <button
        type="button"
        class="quiet"
        :class="{ delete: isDangerous }"
        role="menuitem"
        tabindex="-1"
        :name="name"
        @click="onItemClick(run)"
      >
        {{ text }}
      </button>
    </template>
  </div>
</template>

<style scoped>
/* Over everything but a dialog: a click beside the menu does nothing else. */
.beside {
  position: fixed;
  z-index: 60;
  inset: 0;
  border: 0;
  border-radius: 0;
}

.beside:hover:not(:disabled) {
  background: transparent;
}

.menu {
  position: fixed;
  z-index: 61;
  display: grid;
  min-width: 190px;
  padding: 4px;
  border: 1px solid var(--field-border);
  border-radius: 9px;
  background: var(--surface);
  box-shadow: 0 8px 24px rgb(18 22 31 / 60%);
}

.menu hr {
  width: calc(100% - 8px);
  margin: 4px;
  border: 0;
  border-top: 1px solid var(--border);
}

.menu button {
  justify-content: start;
  min-height: 28px;
  padding: 0 10px;
  border-radius: 6px;
  font-weight: 400;
}

.menu button:focus-visible {
  outline-offset: -2px;
}

.menu .delete {
  color: var(--danger);
}
</style>

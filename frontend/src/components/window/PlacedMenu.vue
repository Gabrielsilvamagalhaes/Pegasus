<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue'
import GlassPlate from '../glass/GlassPlate.vue'
import type { IconName } from '../icons/iconShapes'
import SystemLogo from '../icons/SystemLogo.vue'
import type { SystemName } from '../icons/systemLogos'
import WindowIcon from '../icons/WindowIcon.vue'

/** One action of a menu. */
export interface PlacedMenuItem {
  name: string
  text: string
  /** Shows as something that deletes. */
  isDangerous?: boolean
  /** Has a line above it, which sets it apart from the items before. */
  startsGroup?: boolean
  icon?: IconName
  /** The keys that do the same. */
  keys?: string
  /** Shows that there is such an action, which does nothing now. */
  isDisabled?: boolean
  /** The mark of a system, in place of `icon`. */
  logo?: SystemName
  /** Makes it a choice, which is on or off. */
  isChecked?: boolean
  /** A second line, under the text. */
  detail?: string
  /** The second line tells of something wrong. */
  isAlarming?: boolean
  /** Starts a group with this name. */
  heading?: string
  run(): void
}

/** A menu at a point of the window, kept inside it. A click beside it closes it. */
const props = defineProps<{
  x: number
  y: number
  /** Where the menu ends when it does not fit under `y`, so that it covers no button. */
  above?: number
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
  const lowest = window.innerHeight - offsetHeight - least
  const top = props.above !== undefined && props.y > lowest ? props.above - offsetHeight : props.y
  place.value = {
    left: Math.max(least, Math.min(props.x, window.innerWidth - offsetWidth - least)),
    top: Math.max(least, Math.min(top, lowest)),
  }
  focusItem(0)
})

function buttons(): HTMLElement[] {
  return [...(menu.value?.querySelectorAll<HTMLElement>('[role^=menuitem]:not([disabled])') ?? [])]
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
    data-glass="over"
    data-glass-rows="[role^=menuitem]"
    @keydown="onMenuKey"
  >
    <GlassPlate />
    <template
      v-for="{ name, text, isDangerous, startsGroup, icon, keys, isDisabled, detail, isAlarming, heading, run, logo, isChecked } in items"
      :key="name"
    >
      <hr v-if="startsGroup">
      <p v-if="heading" class="heading">{{ heading }}</p>
      <button
        type="button"
        class="quiet"
        :class="{ delete: isDangerous, tall: detail }"
        :role="isChecked === undefined ? 'menuitem' : 'menuitemcheckbox'"
        :aria-checked="isChecked"
        tabindex="-1"
        :name="name"
        :disabled="isDisabled"
        @click="onItemClick(run)"
      >
        <SystemLogo v-if="logo" :name="logo" :size="18" />
        <WindowIcon v-else-if="icon" class="symbol" :name="icon" :size="18" />
        <span v-if="detail" class="lines">
          <strong>{{ text }}</strong>
          <span :class="{ alarming: isAlarming }">{{ detail }}</span>
        </span>
        <template v-else>{{ text }}</template>
        <kbd v-if="keys">{{ keys }}</kbd>
        <!-- What an item has at its end that only its owner knows of. -->
        <slot name="ending" :item="name" />
        <WindowIcon v-if="isChecked" class="chosen" name="done" :size="16" />
      </button>
    </template>
    <slot />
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

.menu .tall {
  gap: 12px;
  min-height: 44px;
  text-align: left;
}

.symbol {
  color: var(--text-muted);
}

.menu kbd {
  margin-left: auto;
  padding-left: 24px;
  color: var(--text-muted);
  font: 400 12px var(--font-terminal);
}

.chosen {
  margin-left: auto;
  color: var(--you);
}

.lines {
  display: grid;
}

.lines span,
.heading {
  color: var(--text-muted);
  font-size: 12px;
}

.lines .alarming {
  color: var(--danger);
}

.heading {
  margin-top: 4px;
  padding: 8px 10px 2px;
  border-top: 1px solid var(--border);
  font-weight: 600;
}

.menu button:focus-visible {
  outline-offset: -2px;
}

.menu .delete {
  color: var(--danger);
}
</style>

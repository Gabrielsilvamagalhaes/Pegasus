<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { shownText } from '../../services/files/shownText'
import type { EntryRow } from '../../types/files/folderTree'

/** The actions on one entry, near where they were asked for. */
const props = defineProps<{ row: EntryRow; x: number; y: number }>()
const emit = defineEmits<{
  close: []
  open: [row: EntryRow]
  goToFolder: [row: EntryRow]
  copyPath: [row: EntryRow]
  download: [row: EntryRow]
  rename: [row: EntryRow]
  remove: [row: EntryRow]
}>()

const { t } = useI18n()
const name = computed(() => shownText(props.row.entry.name))
const items = computed(() => {
  const { row } = props
  const { kind } = row.entry
  const all = [
    { key: 'open', isOffered: kind !== 'other', run: () => emit('open', row) },
    {
      key: kind === 'folder' ? 'goToThis' : 'goToFolder',
      isOffered: true,
      run: () => emit('goToFolder', row),
    },
    { key: 'copyPath', isOffered: true, run: () => emit('copyPath', row) },
    { key: 'download', isOffered: kind === 'file', run: () => emit('download', row) },
    { key: 'rename', isOffered: true, run: () => emit('rename', row) },
    { key: 'delete', isOffered: true, run: () => emit('remove', row) },
  ]
  return all.filter((item) => item.isOffered)
})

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

/** The keys go back to the tree, unless a dialog or an editor takes them next. */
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
    name="close-entry-menu"
    tabindex="-1"
    :aria-label="t('files.menu.close')"
    @click="close"
    @contextmenu.prevent="close"
  />
  <div
    ref="menu"
    class="menu"
    role="menu"
    tabindex="-1"
    :aria-label="t('files.menu.title', { name })"
    :style="{ left: `${place.left}px`, top: `${place.top}px` }"
    @keydown="onMenuKey"
  >
    <button
      v-for="{ key, run } in items"
      :key="key"
      type="button"
      class="quiet"
      :class="{ delete: key === 'delete' }"
      role="menuitem"
      tabindex="-1"
      :name="`entry-${key}`"
      @click="onItemClick(run)"
    >
      {{ t(`files.menu.${key}`) }}
    </button>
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

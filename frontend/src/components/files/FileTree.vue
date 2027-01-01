<script setup lang="ts">
import { computed, nextTick, onMounted, useId, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { EntryNaming } from '../../composables/files/useEntryNaming'
import { useRowWindow } from '../../composables/files/useRowWindow'
import { useTreeKeys } from '../../composables/files/useTreeKeys'
import { treeRows } from '../../services/files/treeRows'
import type { EntryRow, FolderTree } from '../../types/files/folderTree'
import TreeEntry from './TreeEntry.vue'
import TreeNewEntry from './TreeNewEntry.vue'
import TreeNote from './TreeNote.vue'

/** The files of a server. The focus stays on the tree, and `current` says where it is. */
const props = defineProps<{
  tree: FolderTree
  host: string
  /** Who the session is logged in as. */
  user: string
  terminalFolder: string
  naming: EntryNaming
}>()
const emit = defineEmits<{
  select: [path: string]
  open: [row: EntryRow]
  toggle: [path: string]
  rename: [row: EntryRow]
  remove: [row: EntryRow]
  menu: [row: EntryRow, x: number, y: number]
  unlock: [folder: string]
  folderMenu: [folder: string, x: number, y: number]
}>()

/** The same height is in the style of the rows. */
const rowHeight = 26

const { t } = useI18n()
const id = useId()
const list = useTemplateRef<HTMLElement>('list')
const { newEntry } = props.naming
const rows = computed(() => treeRows(props.tree, newEntry.value))
const { first, end, onScroll, scrollToRow } = useRowWindow(list, () => rows.value.length, rowHeight)
const drawn = computed(() => rows.value.slice(first.value, end.value))
const currentIndex = computed(() => rows.value.findIndex((row) => row.key === props.tree.current))

function showCurrent(): void {
  if (currentIndex.value >= 0) scrollToRow(currentIndex.value)
}
watch(() => props.tree.current, () => nextTick(showCurrent))
onMounted(showCurrent)

/** Shows the line for the name of a new entry, and takes the keys back after it. */
function followNewEntry(): void {
  const index = rows.value.findIndex((row) => row.kind === 'new')
  if (index >= 0) scrollToRow(index)
  else if (document.activeElement === document.body) list.value?.focus()
}
watch(newEntry, () => nextTick(followNewEntry))

function openMenu(row: EntryRow, x: number, y: number): void {
  emit('select', row.path)
  emit('menu', row, x, y)
}

function openMenuBelow(row: EntryRow): void {
  const box = list.value?.querySelector('.current')?.getBoundingClientRect()
  openMenu(row, (box?.left ?? 0) + 40, box?.bottom ?? 0)
}

function onKeydown(event: KeyboardEvent): void {
  // The keys in the name of a new entry are text.
  if (!(event.target instanceof HTMLInputElement)) onTreeKey(event)
}

const onTreeKey = useTreeKeys({
  rows: () => rows.value,
  current: () => props.tree.current,
  select: (path) => emit('select', path),
  toggle: (path) => emit('toggle', path),
  open: (row) => emit('open', row),
  rename: (row) => emit('rename', row),
  remove: (row) => emit('remove', row),
  showMenu: openMenuBelow,
})
</script>

<template>
  <div
    ref="list"
    class="tree"
    data-glass-rows=".entry"
    role="tree"
    tabindex="0"
    :aria-label="t('files.tree.title', { host })"
    :aria-activedescendant="currentIndex < 0 ? undefined : `${id}-${currentIndex}`"
    @keydown="onKeydown"
    @contextmenu.prevent="emit('folderMenu', tree.root, $event.clientX, $event.clientY)"
    @scroll.passive="onScroll"
  >
    <div :style="{ height: `${rows.length * rowHeight}px`, paddingTop: `${first * rowHeight}px` }">
      <template v-for="(row, index) in drawn" :key="row.key">
        <TreeEntry
          v-if="row.kind === 'entry'"
          :id="`${id}-${first + index}`"
          :row="row"
          :current="row.path === tree.current"
          :here="row.path === terminalFolder"
          :user="user"
          @open="emit('open', row)"
          @menu="(x, y) => openMenu(row, x, y)"
        />
        <TreeNewEntry v-else-if="row.kind === 'new'" :row="row" :tree="tree" :naming="naming" />
        <TreeNote
          v-else
          :row="row"
          :user="user"
          @unlock="emit('unlock', row.path)"
          @contextmenu.prevent.stop="emit('folderMenu', row.path, $event.clientX, $event.clientY)"
        />
      </template>
    </div>
  </div>
</template>

<style scoped>
.tree {
  flex: 1 1 0;
  min-height: 0;
  margin-top: 4px;
  /* Room to click beside the entries, also when they fill the tree. */
  padding-bottom: 32px;
  overflow: hidden auto;
}

.tree:focus-visible {
  outline: none;
}

.tree:focus-visible :deep(.current) {
  outline: 2px solid var(--you);
  outline-offset: -2px;
}
</style>

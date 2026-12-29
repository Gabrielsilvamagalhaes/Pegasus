<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { shownText } from '../../services/files/shownText'
import type { EntryRow } from '../../types/files/folderTree'
import PlacedMenu from '../window/PlacedMenu.vue'

/** The actions on one entry, near where they were asked for. */
const props = defineProps<{ row: EntryRow; x: number; y: number }>()
const emit = defineEmits<{
  close: []
  newFile: [folder: string]
  newFolder: [folder: string]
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
  const isFolder = kind === 'folder'
  const all = [
    { key: 'newFile', isOffered: isFolder, run: () => emit('newFile', row.path) },
    { key: 'newFolder', isOffered: isFolder, run: () => emit('newFolder', row.path) },
    { key: 'open', isOffered: kind !== 'other', run: () => emit('open', row) },
    {
      key: isFolder ? 'goToThis' : 'goToFolder',
      isOffered: true,
      run: () => emit('goToFolder', row),
    },
    { key: 'copyPath', isOffered: true, run: () => emit('copyPath', row) },
    { key: 'download', isOffered: kind === 'file', run: () => emit('download', row) },
    { key: 'rename', isOffered: true, run: () => emit('rename', row) },
    { key: 'delete', isOffered: true, run: () => emit('remove', row) },
  ]
  return all
    .filter((item) => item.isOffered)
    .map(({ key, run }) => ({
      name: `entry-${key}`,
      text: t(`files.menu.${key}`),
      isDangerous: key === 'delete',
      startsGroup: isFolder && key === 'open',
      run,
    }))
})
</script>

<template>
  <PlacedMenu
    :x="x"
    :y="y"
    :label="t('files.menu.title', { name })"
    :close-label="t('files.menu.close')"
    close-name="close-entry-menu"
    :items="items"
    @close="emit('close')"
  />
</template>

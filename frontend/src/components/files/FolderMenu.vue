<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { nameOf } from '../../services/files/filePath'
import { shownText } from '../../services/files/shownText'
import PlacedMenu from '../window/PlacedMenu.vue'

/** What can be created in a folder, for a click beside its entries. */
const props = defineProps<{ folder: string; x: number; y: number }>()
const emit = defineEmits<{
  close: []
  newFile: [folder: string]
  newFolder: [folder: string]
}>()

const { t } = useI18n()
const name = computed(() => shownText(nameOf(props.folder)))
const items = computed(() => [
  {
    name: 'folder-newFile',
    text: t('files.menu.newFile'),
    run: () => emit('newFile', props.folder),
  },
  {
    name: 'folder-newFolder',
    text: t('files.menu.newFolder'),
    run: () => emit('newFolder', props.folder),
  },
])
</script>

<template>
  <PlacedMenu
    :x="x"
    :y="y"
    :label="t('files.menu.title', { name })"
    :close-label="t('files.menu.close')"
    close-name="close-folder-menu"
    :items="items"
    @close="emit('close')"
  />
</template>

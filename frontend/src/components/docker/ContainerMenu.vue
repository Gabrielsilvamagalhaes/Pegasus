<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Container, ContainerProgram } from '../../types/docker/docker'
import PlacedMenu from '../window/PlacedMenu.vue'
import DockerButton from './DockerButton.vue'

/** Everything that can be done with one container, behind a button. */
const props = defineProps<{ container: Container; working: boolean }>()
const emit = defineEmits<{ open: [program: ContainerProgram]; copy: [text: string]; remove: [] }>()

const { t } = useI18n()
const place = shallowRef<{ x: number; y: number } | null>(null)
const items = computed(() => {
  const { id, image, isUp } = props.container
  const all = [
    { name: 'menu-shell', key: 'shell', isOffered: isUp, run: () => emit('open', 'shell') },
    { name: 'menu-logs', key: 'logs', isOffered: true, run: () => emit('open', 'logs') },
    { name: 'copy-id', key: 'copyId', isOffered: true, run: () => emit('copy', id) },
    { name: 'copy-image', key: 'copyImage', isOffered: true, run: () => emit('copy', image) },
    {
      name: 'remove-container',
      key: 'remove',
      isOffered: !isUp && !props.working,
      isDangerous: true,
      run: () => emit('remove'),
    },
  ]
  return all
    .filter(({ isOffered }) => isOffered)
    .map((item) => ({ ...item, text: t(`docker.menu.${item.key}`) }))
})

function onMenuClick({ currentTarget }: MouseEvent): void {
  if (!(currentTarget instanceof Element)) return
  const { right, bottom } = currentTarget.getBoundingClientRect()
  // Its least width in PlacedMenu.vue, so that it ends where the button does.
  place.value = { x: right - 190, y: bottom + 2 }
}
</script>

<template>
  <DockerButton
    name="container-menu"
    icon="more"
    :label="t('docker.menu.open', { name: container.name })"
    aria-haspopup="menu"
    :aria-expanded="!!place"
    @click="onMenuClick"
  />
  <PlacedMenu
    v-if="place"
    v-bind="place"
    :label="t('docker.menu.title', { name: container.name })"
    :close-label="t('docker.menu.close')"
    close-name="close-container-menu"
    :items="items"
    @close="place = null"
  />
</template>

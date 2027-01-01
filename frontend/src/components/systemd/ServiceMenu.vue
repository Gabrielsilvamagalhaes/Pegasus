<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SystemdUnit } from '../../types/systemd/systemd'
import DockerButton from '../docker/DockerButton.vue'
import PlacedMenu from '../window/PlacedMenu.vue'

/** What is seldom done with one service, behind a button. */
const props = defineProps<{ service: SystemdUnit; name: string; canReload: boolean }>()
const emit = defineEmits<{ reload: []; copy: [text: string] }>()

const { t } = useI18n()
const place = shallowRef<{ x: number; y: number } | null>(null)
const items = computed(() => {
  const { unit, file } = props.service
  const all = [
    { name: 'reload-service', key: 'reload', isOffered: props.canReload, run: () => emit('reload') },
    { name: 'copy-service', key: 'copyName', isOffered: true, run: () => emit('copy', unit) },
    { name: 'copy-service-file', key: 'copyFile', isOffered: !!file, run: () => emit('copy', file) },
  ]
  return all
    .filter(({ isOffered }) => isOffered)
    .map((item) => ({ ...item, text: t(`systemd.menu.${item.key}`) }))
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
    name="service-menu"
    icon="more"
    :label="t('systemd.menu.open', { name })"
    aria-haspopup="menu"
    :aria-expanded="!!place"
    @click="onMenuClick"
  />
  <PlacedMenu
    v-if="place"
    v-bind="place"
    :label="t('systemd.menu.title', { name })"
    :close-label="t('systemd.menu.close')"
    close-name="close-service-menu"
    :items="items"
    @close="place = null"
  />
</template>

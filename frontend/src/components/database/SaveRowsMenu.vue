<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FileFormat } from '../../types/database/table'
import WindowIcon from '../icons/WindowIcon.vue'
import PlacedMenu from '../window/PlacedMenu.vue'

/** A button that saves rows, in the kind of file that is chosen from its menu. */
const props = defineProps<{ name: string; text: string; disabled?: boolean; title?: string }>()
const emit = defineEmits<{ save: [format: FileFormat] }>()

/** As wide as the menu is in the styles, so that it ends where the button does. */
const menuWidth = 276
const formats: readonly FileFormat[] = ['csv', 'json']

const { t } = useI18n()
const place = shallowRef<{ x: number; y: number; above: number } | null>(null)
const items = computed(() =>
  formats.map((format) => ({
    name: `${props.name}-${format}`,
    text: t(`database.saving.${format}`),
    detail: t(`database.saving.${format}Detail`),
    run: () => emit('save', format),
  })),
)

function onSaveClick({ currentTarget }: MouseEvent): void {
  if (!(currentTarget instanceof Element)) return
  const { right, top, bottom } = currentTarget.getBoundingClientRect()
  place.value = { x: right - menuWidth, y: bottom + 4, above: top - 4 }
}
</script>

<template>
  <div class="save-rows">
    <button
      type="button"
      class="open"
      :name="name"
      :disabled="disabled"
      :title="title"
      aria-haspopup="menu"
      :aria-expanded="!!place"
      @click="onSaveClick"
    >
      <WindowIcon name="download" :size="15" />
      {{ text }}
      <WindowIcon name="chevronDown" :size="14" />
    </button>
    <PlacedMenu
      v-if="place"
      v-bind="place"
      :label="t('database.saving.menu')"
      :close-label="t('database.saving.close')"
      close-name="close-save-menu"
      :items="items"
      @close="place = null"
    />
  </div>
</template>

<style scoped>
.save-rows {
  flex: none;
}

.open {
  min-height: 32px;
  padding: 0 12px;
}

.save-rows :deep(.menu) {
  width: 276px;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { GridCell } from '../../types/database/grid'
import WindowIcon from '../icons/WindowIcon.vue'

/** What a cell shows, and the way to the row that its value points to. */
const props = defineProps<{ cell: GridCell; leads: boolean }>()
const emit = defineEmits<{ follow: [] }>()

/** More than a cell has room for. The rest is only work for the window. */
const shownLetters = 300

const { t } = useI18n()
const text = computed(() => {
  const { note, text: value } = props.cell
  return note ? t(`database.grid.${note}`) : value.slice(0, shownLetters)
})
const title = computed(() => (props.cell.isCut ? t('database.grid.cut') : undefined))
</script>

<template>
  <button
    v-if="leads"
    type="button"
    class="icon"
    name="follow-link"
    :aria-label="t('database.grid.follow')"
    :title="t('database.grid.follow')"
    @click.stop="emit('follow')"
    @keydown.enter.stop
  >
    <WindowIcon name="link" :size="14" />
  </button>
  <span class="text" :title="title">{{ text }}</span>
</template>

<style scoped>
.text {
  display: block;
  padding: 0 12px;
  overflow: hidden;
  line-height: 28px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.icon {
  position: absolute;
  z-index: 1;
  top: 3px;
  left: 3px;
  width: 22px;
  min-height: 22px;
  border-radius: 6px;
  background: var(--surface-selected);
  color: var(--you);
}
</style>

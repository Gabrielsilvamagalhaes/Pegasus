<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { mostPanes, newPaneId } from '../../types/tabs/split'
import WindowIcon from '../icons/WindowIcon.vue'

/** Opens another terminal at the right of the one in front. */

const { t } = useI18n()
const split = useSplitStore()
const shortcuts = useShortcutStore()
const label = computed(() => {
  const isFull = !split.canSplit && !split.boxes.panes.has(newPaneId)
  return isFull ? t('split.full', { most: mostPanes }) : t('split.button')
})
const title = computed(() => {
  const [keys] = shortcuts.bindings.splitRight
  return split.canSplit && keys ? t('split.buttonKeys', { keys }) : label.value
})
</script>

<template>
  <!-- Not `disabled`, which would also hide why it does nothing. -->
  <button
    type="button"
    class="icon split-right"
    name="split-right"
    :aria-disabled="!split.canSplit"
    :aria-label="label"
    :title="title"
    @click="split.openNewPane()"
  >
    <WindowIcon name="split" :size="17" />
  </button>
</template>

<style scoped>
.split-right {
  flex: none;
  width: 28px;
  min-height: 28px;
}

.split-right[aria-disabled="true"] {
  opacity: 0.5;
}

.split-right[aria-disabled="true"]:hover {
  background: transparent;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabClosing } from '../../composables/files/useTabClosing'
import { useTabName } from '../../composables/tabs/useTabName'
import { useTabRenaming } from '../../composables/tabs/useTabRenaming'
import { useViewClosing } from '../../composables/tabs/useViewClosing'
import { useViewName } from '../../composables/tabs/useViewName'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import { useTabListStore } from '../../stores/tabs/useTabListStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { ListKey } from '../../types/tabs/tabList'
import PlacedMenu, { type PlacedMenuItem } from '../window/PlacedMenu.vue'

/** What can be done to a tab of the list, without dragging it. */
const props = defineProps<{ listKey: ListKey; x: number; y: number }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const tabs = useTabStore()
const list = useTabListStore()
const { bindings } = useShortcutStore()
const { rename } = useTabRenaming()
const closeTab = useTabClosing(injectRequired(terminalServiceKey))
const closeView = useViewClosing()
const nameOf = useTabName()
const viewNameOf = useViewName()

const terminal = computed(() => tabs.tabs.find(({ tabId }) => tabId === props.listKey))
const name = computed(() => {
  const entry = list.entries[list.indexOf(props.listKey)]
  if (entry?.kind === 'view') return viewNameOf(entry.view)
  return terminal.value ? nameOf(terminal.value) : ''
})
const naming = computed(
  (): PlacedMenuItem => ({
    name: 'rename-tab',
    text: t('tabs.menu.rename'),
    keys: bindings.renameTab[0],
    run: () => rename(props.listKey),
  }),
)
const moves = computed((): PlacedMenuItem[] => [
  {
    name: 'move-tab-up',
    text: t('tabs.menu.moveUp'),
    keys: bindings.moveTabUp[0],
    isDisabled: !list.canStep(props.listKey, -1),
    startsGroup: terminal.value !== undefined,
    run: () => list.moveBy(props.listKey, -1),
  },
  {
    name: 'move-tab-down',
    text: t('tabs.menu.moveDown'),
    keys: bindings.moveTabDown[0],
    isDisabled: !list.canStep(props.listKey, 1),
    run: () => list.moveBy(props.listKey, 1),
  },
])
const closing = computed(
  (): PlacedMenuItem => ({
    name: 'menu-close-tab',
    text: t('tabs.menu.closeTab'),
    keys: bindings.closeTab[0],
    startsGroup: true,
    run: () => (terminal.value ? closeTab : closeView)(props.listKey),
  }),
)
const items = computed(() => [
  ...(terminal.value ? [naming.value] : []),
  ...moves.value,
  closing.value,
])
</script>

<template>
  <PlacedMenu
    :x="x"
    :y="y"
    :label="t('tabs.menu.title', { name })"
    :close-label="t('tabs.menu.close')"
    close-name="close-tab-menu"
    :items="items"
    @close="emit('close')"
  />
</template>

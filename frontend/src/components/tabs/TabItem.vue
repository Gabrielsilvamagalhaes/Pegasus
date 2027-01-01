<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabName } from '../../composables/tabs/useTabName'
import { useTabRenaming } from '../../composables/tabs/useTabRenaming'
import { useTabRenameStore } from '../../stores/tabs/useTabRenameStore'
import type { SessionTab } from '../../types/tabs/tab'
import TabDetail from './TabDetail.vue'
import TabNameField from './TabNameField.vue'
import TabRow from './TabRow.vue'
import type { TabExtension } from './tabExtensions'

const props = defineProps<{
  tab: SessionTab
  active: boolean
  decorations: readonly TabExtension[]
}>()
const emit = defineEmits<{ activate: []; close: [] }>()

const { t } = useI18n()
const nameOf = useTabName()
const title = computed(() => nameOf(props.tab))
const naming = useTabRenameStore()
const { rename } = useTabRenaming()
</script>

<template>
  <TabNameField
    v-if="naming.renamed === tab.tabId"
    :class="{ active }"
    :tab="tab"
    :data-tab="tab.tabId"
  >
    <component :is="mark" v-for="(mark, index) in decorations" :key="index" :tab="tab" />
  </TabNameField>
  <TabRow
    v-else
    :title="title"
    :active="active"
    :class="{ waiting: tab.waiting }"
    :hint="t('tabs.bar.renameHint', { name: title })"
    :data-tab="tab.tabId"
    @activate="emit('activate')"
    @close="emit('close')"
    @rename="rename(tab.tabId)"
  >
    <template #detail><TabDetail :tab="tab" /></template>
    <component :is="mark" v-for="(mark, index) in decorations" :key="index" :tab="tab" />
  </TabRow>
</template>

<style scoped>
/* Not connected yet: nothing runs in it. */
.waiting :deep(.symbol),
.waiting:not(.active) :deep(.title) {
  color: var(--text-muted);
}
</style>

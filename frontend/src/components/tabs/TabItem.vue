<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SessionTab } from '../../types/tabs/tab'
import TabDetail from './TabDetail.vue'
import TabRow from './TabRow.vue'
import type { TabExtension } from './tabExtensions'

const props = defineProps<{
  tab: SessionTab
  active: boolean
  decorations: readonly TabExtension[]
}>()
const emit = defineEmits<{ activate: []; close: [] }>()

const { t } = useI18n()
const title = computed(
  () => props.tab.program?.name || props.tab.label || t('tabs.bar.target', { ...props.tab }),
)
</script>

<template>
  <TabRow
    :title="title"
    :active="active"
    :data-tab="tab.tabId"
    @activate="emit('activate')"
    @close="emit('close')"
  >
    <template #detail><TabDetail :tab="tab" /></template>
    <component :is="mark" v-for="(mark, index) in decorations" :key="index" :tab="tab" />
  </TabRow>
</template>

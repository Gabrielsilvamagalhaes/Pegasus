<script setup lang="ts">
import { computed } from 'vue'
import { useTabName } from '../../composables/tabs/useTabName'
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

const nameOf = useTabName()
const title = computed(() => nameOf(props.tab))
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

<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWaitingRequests } from '../../composables/approval/useWaitingRequests'
import { approvalServiceKey } from '../../services/approval/approvalService'
import type { ViewTab } from '../../types/tabs/viewTab'
import WindowIcon from '../icons/WindowIcon.vue'
import TabRow from './TabRow.vue'

const props = defineProps<{ view: ViewTab; active: boolean }>()
const emit = defineEmits<{ activate: []; close: [] }>()

const icons = {
  approvals: 'check',
  agentchanges: 'fileDifference',
  audit: 'log',
  monitoring: 'pulse',
} as const

const { t } = useI18n()
const waiting = useWaitingRequests(inject(approvalServiceKey, null))
const title = computed(() =>
  props.view.kind === 'monitoring' ? props.view.server.name : t(`activity.${props.view.kind}.title`),
)
const detail = computed(() => {
  const { kind } = props.view
  if (kind === 'monitoring') return t('activity.monitoring.title')
  return t(`activity.${kind}.detail`, waiting.value.length)
})
</script>

<template>
  <TabRow
    :title="title"
    :active="active"
    :data-view="view.viewId"
    @activate="emit('activate')"
    @close="emit('close')"
  >
    <template #detail><span class="detail">{{ detail }}</span></template>
    <WindowIcon class="symbol" :name="icons[view.kind]" :size="18" />
  </TabRow>
</template>

<style scoped>
.symbol {
  order: -1;
  color: var(--text-muted);
}

.detail {
  max-width: 100%;
  overflow: hidden;
  color: var(--text-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

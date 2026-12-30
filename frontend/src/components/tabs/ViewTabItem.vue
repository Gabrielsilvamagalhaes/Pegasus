<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWaitingRequests } from '../../composables/approval/useWaitingRequests'
import { useDatabasePlace } from '../../composables/database/useDatabasePlace'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import type { ViewTab } from '../../types/tabs/viewTab'
import MysqlLogo from '../icons/MysqlLogo.vue'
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
const databases = useDatabaseStore()
const { detailOf } = useDatabasePlace()
const connection = computed(() =>
  props.view.kind === 'database' ? databases.find(props.view.connectionId) : null,
)
const title = computed(() => {
  const { view } = props
  if (view.kind === 'database') return connection.value?.name ?? ''
  return view.kind === 'monitoring' ? view.server.name : t(`activity.${view.kind}.title`)
})
const detail = computed(() => {
  const { kind } = props.view
  if (kind === 'database') return connection.value ? detailOf(connection.value) : ''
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
    <MysqlLogo v-if="view.kind === 'database'" class="symbol" />
    <WindowIcon v-else class="symbol" :name="icons[view.kind]" :size="18" />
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

<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWaitingRequests } from '../../composables/approval/useWaitingRequests'
import { useDatabasePlace } from '../../composables/database/useDatabasePlace'
import { useAlertText } from '../../composables/serveralert/useAlertText'
import { alertsOfServer, useServerAlerts } from '../../composables/serveralert/useServerAlerts'
import { useViewName } from '../../composables/tabs/useViewName'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { serverAlertServiceKey } from '../../services/serveralert/serverAlertService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import type { ViewTab } from '../../types/tabs/viewTab'
import TabRow from './TabRow.vue'
import ViewTabSymbol from './ViewTabSymbol.vue'

const props = defineProps<{ view: ViewTab; active: boolean }>()
const emit = defineEmits<{ activate: []; close: [] }>()

const { t } = useI18n()
const waiting = useWaitingRequests(inject(approvalServiceKey, null))
const alerts = useServerAlerts(inject(serverAlertServiceKey, null))
const { line } = useAlertText()
const alarm = computed(() =>
  props.view.kind === 'monitoring' ? line(alertsOfServer(alerts.value, props.view.server)) : '',
)
const databases = useDatabaseStore()
const { detailOf } = useDatabasePlace()
const connection = computed(() =>
  props.view.kind === 'database' ? databases.find(props.view.connectionId) : null,
)
const nameOf = useViewName()
const title = computed(() => nameOf(props.view))
const detail = computed(() => {
  const { kind } = props.view
  if (kind === 'database') return connection.value ? detailOf(connection.value) : ''
  if (kind === 'monitoring') return alarm.value || t('activity.monitoring.title')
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
    <template #detail><span class="detail" :class="{ alarming: alarm }">{{ detail }}</span></template>
    <ViewTabSymbol class="symbol" :view="view" />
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

.detail.alarming {
  color: var(--danger);
}
</style>

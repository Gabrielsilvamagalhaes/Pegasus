<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import CpuPanel from '../../components/monitoring/CpuPanel.vue'
import MemoryPanel from '../../components/monitoring/MemoryPanel.vue'
import MonitoringNotice from '../../components/monitoring/MonitoringNotice.vue'
import RegionLine from '../../components/monitoring/RegionLine.vue'
import StorageTable from '../../components/monitoring/StorageTable.vue'
import AlertLimitsControl from '../../components/serveralert/AlertLimitsControl.vue'
import AlertStrips from '../../components/serveralert/AlertStrips.vue'
import ViewFrame from '../../components/tabs/ViewFrame.vue'
import { useMonitoredSession } from '../../composables/monitoring/useMonitoredSession'
import { readingPauses, useServerReadings } from '../../composables/monitoring/useServerReadings'
import { useServerRegion } from '../../composables/monitoring/useServerRegion'
import { useSystemText } from '../../composables/monitoring/useSystemText'
import { alertsOfServer, useServerAlerts } from '../../composables/serveralert/useServerAlerts'
import { useServerLimits } from '../../composables/serveralert/useServerLimits'
import type { MonitoringService } from '../../services/monitoring/monitoringService'
import { serverAlertServiceKey } from '../../services/serveralert/serverAlertService'
import type { ServerPlace } from '../../types/tabs/viewTab'

/** What one server has and uses, for as long as it has a live tab. */
const props = defineProps<{ service: MonitoringService; server: ServerPlace }>()

const { t } = useI18n()
const { sessionId, endedTab } = useMonitoredSession(() => props.server)
const { reading, readAt, failure, cpu, memory } = useServerReadings(
  props.service,
  () => sessionId.value,
)
const region = useServerRegion(props.service, () => sessionId.value)
// Optional: a window built without the service has no alerts.
const alertService = inject(serverAlertServiceKey, null)
const alerts = useServerAlerts(alertService)
const serverAlerts = computed(() => alertsOfServer(alerts.value, props.server))
const limitsEditing = useServerLimits(alertService, () => props.server)
const { limits } = limitsEditing
const systemText = useSystemText()
const detail = computed(() => {
  if (reading.value) return systemText(reading.value.system)
  return sessionId.value && !failure.value ? t('monitoring.reading') : ''
})
</script>

<template>
  <ViewFrame :title="server.name" :detail="detail">
    <template v-if="sessionId && reading" #actions>
      <p class="pace">{{ t('monitoring.pace', { seconds: readingPauses.usual / 1000 }) }}</p>
      <AlertLimitsControl v-if="limits" :name="server.name" :editing="limitsEditing" />
    </template>
    <template v-if="region && reading" #more><RegionLine :region="region" /></template>
    <div class="parts">
      <MonitoringNotice
        :server="server"
        :is-connected="!!sessionId"
        :read-at="readAt"
        :failure="failure"
        :ended-tab="endedTab"
      />
      <AlertStrips :alerts="serverAlerts" />
      <template v-if="reading">
        <div class="pair">
          <CpuPanel :cpu="reading.cpu" :points="cpu" :limit="limits?.cpu" />
          <MemoryPanel :memory="reading.memory" :points="memory" :limit="limits?.memory" />
        </div>
        <StorageTable
          :filesystems="reading.filesystems"
          :failure="reading.storageFailure"
          :limit="limits?.storage"
        />
      </template>
    </div>
  </ViewFrame>
</template>

<style scoped>
.pace {
  color: var(--text-muted);
}

.parts {
  display: grid;
  gap: 26px;
  max-width: 1040px;
}

.pair {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(300px, 100%), 1fr));
  gap: 24px 36px;
}
</style>

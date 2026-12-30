<script setup lang="ts">
import { inject, nextTick, onBeforeUnmount, useTemplateRef, watch } from 'vue'
import { useHostLayerCover } from '../../composables/hosts/useHostLayerCover'
import { agentChangesServiceKey } from '../../services/agentchanges/agentChangesService'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { auditServiceKey } from '../../services/audit/auditService'
import { databaseServiceKey } from '../../services/database/databaseService'
import { monitoringServiceKey } from '../../services/monitoring/monitoringService'
import { trayServiceKey } from '../../services/tray/trayService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import type { ConnectionId } from '../../types/database/connection'
import AgentChangesView from '../../views/agentchanges/AgentChangesView.vue'
import ApprovalsView from '../../views/approval/ApprovalsView.vue'
import AuditView from '../../views/audit/AuditView.vue'
import DatabaseView from '../../views/database/DatabaseView.vue'
import MonitoringView from '../../views/monitoring/MonitoringView.vue'

/** The views that are open as tabs, over the terminals. One that is not in front goes on. */

const approvals = inject(approvalServiceKey, null)
const agentChanges = inject(agentChangesServiceKey, null)
const audit = inject(auditServiceKey, null)
const monitoring = inject(monitoringServiceKey, null)
const databases = inject(databaseServiceKey, null)

const tabs = useTabStore()
const viewTabs = useViewTabStore()
// The system tray only tells that a request waits: it is read and answered here.
const stopWaiting = inject(trayServiceKey, null)?.onRequestsWanted(() =>
  viewTabs.open({ kind: 'approvals' }),
)
onBeforeUnmount(() => stopWaiting?.())
const databaseStore = useDatabaseStore()
const isHostInFront = useHostLayerCover()
const layer = useTemplateRef<HTMLElement>('layer')

/** None once the connection was deleted, and one otherwise. */
function openDatabases(id: ConnectionId) {
  const link = databaseStore.links[id]
  const connection = databaseStore.find(id)
  return link && connection ? [{ link, connection }] : []
}

// The user asked for it, and the keys that scroll it must not stay with what it covers.
watch(
  () => [tabs.activeViewId, tabs.selections],
  async () => {
    if (!tabs.activeViewId) return
    await nextTick()
    layer.value?.focus({ preventScroll: true })
  },
)
</script>

<template>
  <div
    v-show="tabs.activeViewId"
    ref="layer"
    class="view-layer"
    tabindex="-1"
    :inert="isHostInFront"
  >
    <template v-for="view in viewTabs.views" :key="view.viewId">
      <div v-show="view.viewId === tabs.activeViewId" class="place" :data-view-panel="view.viewId">
        <ApprovalsView v-if="view.kind === 'approvals' && approvals" :service="approvals" />
        <AgentChangesView
          v-else-if="view.kind === 'agentchanges' && agentChanges"
          :service="agentChanges"
          :shown="view.viewId === tabs.activeViewId"
        />
        <AuditView
          v-else-if="view.kind === 'audit' && audit"
          :service="audit"
          :shown="view.viewId === tabs.activeViewId"
        />
        <MonitoringView
          v-else-if="view.kind === 'monitoring' && monitoring"
          :service="monitoring"
          :server="view.server"
        />
        <template v-else-if="view.kind === 'database' && databases">
          <DatabaseView
            v-for="open in openDatabases(view.connectionId)"
            :key="open.link.id"
            :service="databases"
            :link="open.link"
            :connection="open.connection"
          />
        </template>
      </div>
    </template>
  </div>
</template>

<style scoped>
/* Over the terminals and their layers, under .host-layer in HostWorkspaceLayer.vue. */
.view-layer {
  position: absolute;
  z-index: 15;
  inset: 0;
  outline: none;
  background: var(--surface);
}

.place {
  height: 100%;
}
</style>

<script setup lang="ts">
import { computed, inject, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWaitingRequests } from '../../composables/approval/useWaitingRequests'
import { connectedServers } from '../../composables/monitoring/connectedServers'
import { useAlertText } from '../../composables/serveralert/useAlertText'
import { alertsOfServer, useServerAlerts } from '../../composables/serveralert/useServerAlerts'
import { agentChangesServiceKey } from '../../services/agentchanges/agentChangesService'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { auditServiceKey } from '../../services/audit/auditService'
import { monitoringServiceKey } from '../../services/monitoring/monitoringService'
import { serverAlertServiceKey } from '../../services/serveralert/serverAlertService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import type { ServerPlace, WindowView } from '../../types/tabs/viewTab'
import WindowIcon from '../icons/WindowIcon.vue'
import AlertMark from '../serveralert/AlertMark.vue'
import PlacedMenu, { type PlacedMenuItem } from '../window/PlacedMenu.vue'

/** Opens approvals, the agent changes, the audit log and the monitoring of each connected server in a tab. */

// Optional: a window built without a service offers nothing about it.
const approvals = inject(approvalServiceKey, null)
const agentChanges = inject(agentChangesServiceKey, null)
const audit = inject(auditServiceKey, null)
const monitoring = inject(monitoringServiceKey, null)

/** As wide as the menu is in the styles, so that it ends where the button does. */
const menuWidth = 292

const { t } = useI18n()
const tabs = useTabStore()
const views = useViewTabStore()
const waiting = useWaitingRequests(approvals)
const alerts = useServerAlerts(inject(serverAlertServiceKey, null))
const { line } = useAlertText()
const place = shallowRef<{ x: number; y: number } | null>(null)
const label = computed(() => {
  const count = waiting.value.length
  const alertCount = alerts.value.length
  if (!count) return alertCount ? t('activity.alerts', alertCount) : t('activity.title')
  const waitingText = t('activity.waiting', count)
  if (!alertCount) return waitingText
  const alertText = t('serveralert.count', alertCount)
  return t('activity.waitingAndAlerts', { waiting: waitingText, alerts: alertText })
})

const pages = computed((): PlacedMenuItem[] => [
  ...(approvals ? [pageItem('approvals', 'check')] : []),
  ...(agentChanges ? [pageItem('agentchanges', 'fileDifference')] : []),
  ...(audit ? [pageItem('audit', 'log')] : []),
])
const servers = computed((): PlacedMenuItem[] =>
  (monitoring ? connectedServers(tabs.tabs) : []).map(serverItem),
)

function serverItem(server: ServerPlace, index: number): PlacedMenuItem {
  const alarm = line(alertsOfServer(alerts.value, server))
  return {
    name: `monitor-${server.user}@${server.address}:${server.port}`,
    text: server.name,
    detail: alarm || t('activity.monitoring.detail'),
    isAlarming: !!alarm,
    icon: 'pulse',
    heading: index ? undefined : t('activity.monitoring.title'),
    run: () => views.open({ kind: 'monitoring', server }),
  }
}

function pageItem(
  kind: Exclude<WindowView['kind'], 'monitoring' | 'database'>,
  icon: 'check' | 'fileDifference' | 'log',
): PlacedMenuItem {
  return {
    name: `open-${kind}`,
    text: t(`activity.${kind}.title`),
    detail: t(`activity.${kind}.detail`, waiting.value.length),
    icon,
    run: () => views.open({ kind }),
  }
}

function onActivityClick({ currentTarget }: MouseEvent): void {
  if (!(currentTarget instanceof Element)) return
  const { right, bottom } = currentTarget.getBoundingClientRect()
  place.value = { x: right - menuWidth, y: bottom + 4 }
}
</script>

<template>
  <button
    v-if="approvals || agentChanges || audit || monitoring"
    type="button"
    class="quiet toggle"
    name="toggle-activity"
    data-glass="cap"
    aria-haspopup="menu"
    :aria-expanded="!!place"
    :aria-label="label"
    :title="label"
    @click="onActivityClick"
  >
    <WindowIcon name="pulse" :size="17" />
    <span class="word">{{ t('activity.title') }}</span>
    <span v-if="waiting.length" class="count">{{ waiting.length }}</span>
    <AlertMark v-if="alerts.length" :count="alerts.length" />
    <WindowIcon class="word" name="chevronDown" :size="14" />
  </button>
  <div v-if="place" class="activity-menu">
    <PlacedMenu
      v-bind="place"
      :label="t('activity.title')"
      :close-label="t('activity.closeMenu')"
      close-name="close-activity-menu"
      :items="[...pages, ...servers]"
      @close="place = null"
    >
      <p v-if="monitoring && !servers.length" class="none">
        <strong>{{ t('activity.monitoring.title') }}</strong>
        {{ t('activity.monitoring.empty') }}
      </p>
    </PlacedMenu>
  </div>
</template>

<style scoped>
.toggle {
  position: relative;
  gap: 7px;
  min-height: 28px;
  padding: 0 8px 0 10px;
}

.toggle[aria-expanded="true"] {
  background: var(--surface-selected);
}

.count {
  min-width: 18px;
  padding: 0 5px;
  border-radius: 9px;
  background: var(--agent);
  color: var(--text-on-color);
  font: 700 12px / 18px var(--font-ui);
}

/* The header moves the window, and the menu must not. */
.activity-menu {
  --wails-draggable: no-drag;

  position: absolute;
}

.activity-menu :deep(.menu) {
  width: 292px;
}

.none {
  display: grid;
  margin-top: 4px;
  padding: 8px 10px;
  border-top: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 12px;
}

/* Under this width the header has no room for the word beside the search. */
@media (max-width: 1000px) {
  .toggle {
    width: 32px;
    padding: 0;
  }

  .word {
    display: none;
  }

  .count {
    position: absolute;
    top: -2px;
    right: -5px;
    min-width: 16px;
    padding: 0 4px;
    font-size: 11px;
    line-height: 16px;
  }
}
</style>
